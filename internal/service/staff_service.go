package service

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/pkg/hash"
)

var (
	staffPositions = []string{
		model.RoleTeacher, model.RoleInstructor, model.RoleAdmin, model.RoleHR, model.RoleMechanic,
	}
	employeeStatuses = []string{model.EmployeeActive, model.EmployeeDismissed}
)

// IStaffService — «StaffService (Учёт кадров)».
type IStaffService interface {
	List(ctx context.Context, q dto.StaffListQuery) (*dto.EmployeeListResponse, error) // просмотретьСведенияОСотрудниках
	Get(ctx context.Context, id int64) (*dto.EmployeeResponse, error)
	Create(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error)                              // добавитьСотрудника
	Update(ctx context.Context, id int64, req dto.EmployeeRequest) (*dto.EmployeeResponse, error)                          // редактироватьДанныеСотрудника
	ChangeAssignment(ctx context.Context, actorUserID, id int64, req dto.AssignmentRequest) (*dto.EmployeeResponse, error) // изменитьДолжностьИСтатус
	Dismiss(ctx context.Context, actorUserID, id int64) error
	CreateAccount(ctx context.Context, id int64, req dto.AccountRequest) (*dto.EmployeeResponse, error)
	Structure(ctx context.Context) (*dto.StructureResponse, error) // просмотретьШтатнуюСтруктуру
}

type staffService struct {
	users repository.IUserRepo
}

func NewStaffService(users repository.IUserRepo) IStaffService {
	return &staffService{users: users}
}

func (s *staffService) List(ctx context.Context, q dto.StaffListQuery) (*dto.EmployeeListResponse, error) {
	if q.Position != "" && !slices.Contains(staffPositions, q.Position) {
		return nil, apperror.Validation("Неизвестная должность")
	}
	if q.Status != "" && !slices.Contains(employeeStatuses, q.Status) {
		return nil, apperror.Validation("Статус: active или dismissed")
	}

	rows, err := s.users.ListEmployees(ctx, q.Position, q.Status)
	if err != nil {
		return nil, err
	}

	// Поиск делаем здесь, а не в SQL: LIKE в SQLite не различает регистр только у латиницы,
	// а strings.ToLower в Go понимает кириллицу.
	needle := strings.ToLower(strings.TrimSpace(q.Search))
	filtered := make([]model.EmployeeRow, 0, len(rows))
	for _, r := range rows {
		hay := strings.ToLower(strings.Join(
			[]string{r.LastName, r.FirstName, deref(r.MiddleName), deref(r.Phone)}, " "))
		if needle == "" || strings.Contains(hay, needle) {
			filtered = append(filtered, r)
		}
	}

	page, size := normalizePage(q.Page, q.PageSize)
	total := len(filtered)
	start := min((page-1)*size, total)
	end := min(start+size, total)

	items := make([]dto.EmployeeResponse, 0, end-start)
	for _, r := range filtered[start:end] {
		items = append(items, toEmployeeResponse(r))
	}
	return &dto.EmployeeListResponse{Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *staffService) Get(ctx context.Context, id int64) (*dto.EmployeeResponse, error) {
	row, err := s.users.GetEmployee(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toEmployeeResponse(*row)
	return &resp, nil
}

func (s *staffService) Create(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
	e, err := employeeFromRequest(req.EmployeeRequest)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(staffPositions, req.Position) {
		return nil, apperror.Validation("Укажите должность: teacher, instructor, admin, hr или mechanic")
	}
	e.Position = req.Position

	var acc *repository.NewAccount
	if req.Account != nil {
		a, err := s.buildAccount(*req.Account, req.Position)
		if err != nil {
			return nil, err
		}
		acc = a
	}

	id, err := s.users.CreateEmployee(ctx, e, acc)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *staffService) Update(ctx context.Context, id int64, req dto.EmployeeRequest) (*dto.EmployeeResponse, error) {
	e, err := employeeFromRequest(req)
	if err != nil {
		return nil, err
	}
	e.ID = id
	if err := s.users.UpdateEmployee(ctx, e); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *staffService) ChangeAssignment(ctx context.Context, actorUserID, id int64, req dto.AssignmentRequest) (*dto.EmployeeResponse, error) {
	if !slices.Contains(staffPositions, req.Position) {
		return nil, apperror.Validation("Неизвестная должность")
	}
	if !slices.Contains(employeeStatuses, req.Status) {
		return nil, apperror.Validation("Статус: active или dismissed")
	}
	if err := s.applyAssignment(ctx, actorUserID, id, req.Position, req.Status); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// Dismiss — «удаление» сотрудника: на самом деле увольнение, запись остаётся для истории.
func (s *staffService) Dismiss(ctx context.Context, actorUserID, id int64) error {
	cur, err := s.users.GetEmployee(ctx, id)
	if err != nil {
		return err
	}
	return s.applyAssignment(ctx, actorUserID, id, cur.Position, model.EmployeeDismissed)
}

// applyAssignment — общая логика для смены должности/статуса и увольнения.
func (s *staffService) applyAssignment(ctx context.Context, actorUserID, id int64, position, status string) error {
	cur, err := s.users.GetEmployee(ctx, id)
	if err != nil {
		return err
	}

	dismissing := status == model.EmployeeDismissed && cur.Status != model.EmployeeDismissed
	moving := position != cur.Position

	// Восстановление в штате без смены должности — проверки не нужны
	if !dismissing && !moving {
		return s.users.SetEmployeeAssignment(ctx, id, position, status)
	}

	// 1. Нельзя трогать самого себя
	actor, err := s.users.FindByID(ctx, actorUserID)
	if err != nil {
		return err
	}
	if actor.EmployeeID != nil && *actor.EmployeeID == id {
		return apperror.ErrSelfAction
	}

	// 2. Нельзя убрать человека с занятий, которые ещё впереди
	has, err := s.users.HasPlannedLessons(ctx, id, time.Now().Format("2006-01-02"))
	if err != nil {
		return err
	}
	if has {
		return apperror.ErrHasPlannedLessons
	}

	return s.users.SetEmployeeAssignment(ctx, id, position, status)
}

func (s *staffService) CreateAccount(ctx context.Context, id int64, req dto.AccountRequest) (*dto.EmployeeResponse, error) {
	cur, err := s.users.GetEmployee(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.Status == model.EmployeeDismissed {
		return nil, apperror.Validation("Нельзя создать учётную запись уволенному сотруднику")
	}
	if cur.AccountID != nil {
		return nil, apperror.ErrAccountExists
	}

	acc, err := s.buildAccount(req, cur.Position)
	if err != nil {
		return nil, err
	}
	if err := s.users.CreateEmployeeAccount(ctx, id, *acc); err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

func (s *staffService) Structure(ctx context.Context) (*dto.StructureResponse, error) {
	rows, err := s.users.EmployeeStructure(ctx)
	if err != nil {
		return nil, err
	}
	resp := &dto.StructureResponse{Items: make([]dto.StructureItem, 0, len(rows))}
	for _, r := range rows {
		resp.Items = append(resp.Items, dto.StructureItem{Position: r.Position, Active: r.Active, Dismissed: r.Dismissed})
		resp.TotalActive += r.Active
		resp.TotalDismissed += r.Dismissed
	}
	return resp, nil
}

func (s *staffService) buildAccount(req dto.AccountRequest, role string) (*repository.NewAccount, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}
	h, err := hash.Password(req.Password)
	if err != nil {
		return nil, err
	}
	return &repository.NewAccount{Email: email, PasswordHash: h, Role: role}, nil
}

// employeeFromRequest проверяет и очищает личные данные (общая часть для create и update).
func employeeFromRequest(req dto.EmployeeRequest) (model.Employee, error) {
	last, first := strings.TrimSpace(req.LastName), strings.TrimSpace(req.FirstName)
	middle, phone := strings.TrimSpace(req.MiddleName), strings.TrimSpace(req.Phone)
	room := strings.TrimSpace(req.Classroom)

	switch {
	case last == "" || first == "":
		return model.Employee{}, apperror.Validation("Укажите фамилию и имя")
	case utf8.RuneCountInString(last) > 100 || utf8.RuneCountInString(first) > 100 ||
		utf8.RuneCountInString(middle) > 100:
		return model.Employee{}, apperror.Validation("ФИО слишком длинное (максимум 100 символов)")
	case phone != "" && !phoneRe.MatchString(phone):
		return model.Employee{}, apperror.Validation("Некорректный номер телефона")
	case req.ExperienceYears != nil && (*req.ExperienceYears < 0 || *req.ExperienceYears > 70):
		return model.Employee{}, apperror.Validation("Стаж должен быть от 0 до 70 лет")
	case utf8.RuneCountInString(room) > 20:
		return model.Employee{}, apperror.Validation("Номер кабинета слишком длинный")
	}

	return model.Employee{
		LastName: last, FirstName: first, MiddleName: emptyToNil(middle),
		Phone: emptyToNil(phone), ExperienceYears: req.ExperienceYears, Classroom: emptyToNil(room),
	}, nil
}

func toEmployeeResponse(r model.EmployeeRow) dto.EmployeeResponse {
	resp := dto.EmployeeResponse{
		ID: r.ID, LastName: r.LastName, FirstName: r.FirstName, MiddleName: r.MiddleName,
		FullName:  fullName(r.LastName, r.FirstName, r.MiddleName),
		ShortName: shortName(r.LastName, r.FirstName, r.MiddleName),
		Position:  r.Position, Status: r.Status,
		Phone: r.Phone, ExperienceYears: r.ExperienceYears, Classroom: r.Classroom,
	}
	if r.AccountEmail != nil {
		resp.Account = &dto.EmployeeAccount{Email: *r.AccountEmail, Status: deref(r.AccountStatus)}
	}
	return resp
}
