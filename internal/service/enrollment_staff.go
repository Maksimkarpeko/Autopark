package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

// Actor — кто выполняет запрос (берётся из токена).
type Actor struct {
	UserID int64
	Role   string
}

var (
	studentStatuses = []string{model.StatusNew, model.StatusStudying, model.StatusGraduated, model.StatusExpelled}
	groupStatuses   = []string{"studying", "exam_prep", "finished"}
	studyForms      = []string{"day", "evening", "weekend"}
	categories      = []string{"A", "B", "C", "D"}
	docTypes        = []string{model.DocPassport, model.DocMedical, model.DocOther}
)

// ======================= Учащиеся =======================

func (s *enrollmentService) ListStudents(ctx context.Context, q dto.StudentListQuery) (*dto.Page[dto.StudentResponse], error) {
	if q.Status != "" && !slices.Contains(studentStatuses, q.Status) {
		return nil, apperror.Validation("Статус учащегося: new, studying, graduated или expelled")
	}
	rows, err := s.students.ListStudents(ctx, repository.StudentFilter{GroupID: q.GroupID, Status: q.Status})
	if err != nil {
		return nil, err
	}
	return studentPage(rows, q.Search, q.Page, q.PageSize), nil
}

// studentPage: поиск без учёта регистра (в Go, а не в SQL — см. сотрудников) + страница.
func studentPage(rows []model.StudentRow, search string, page, size int) *dto.Page[dto.StudentResponse] {
	needle := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]model.StudentRow, 0, len(rows))
	for _, r := range rows {
		hay := strings.ToLower(strings.Join([]string{
			r.LastName, r.FirstName, deref(r.MiddleName), deref(r.Phone), deref(r.Email), deref(r.ContractNumber),
		}, " "))
		if needle == "" || strings.Contains(hay, needle) {
			filtered = append(filtered, r)
		}
	}

	chunk, total, p, sz := paginate(filtered, page, size)
	today := todayUTC()
	items := make([]dto.StudentResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, toStudentResponse(r, today))
	}
	return &dto.Page[dto.StudentResponse]{Items: items, Total: total, Page: p, PageSize: sz}
}

func (s *enrollmentService) GetStudent(ctx context.Context, id int64) (*dto.StudentResponse, error) {
	row, err := s.students.GetStudent(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toStudentResponse(*row, todayUTC())
	return &resp, nil
}

func (s *enrollmentService) CreateStudent(ctx context.Context, req dto.CreateStudentRequest) (*dto.StudentResponse, error) {
	st, err := studentFromRequest(req.StudentRequest, todayUTC())
	if err != nil {
		return nil, err
	}
	if err := s.requireGroup(ctx, req.GroupID); err != nil {
		return nil, err
	}
	st.GroupID = req.GroupID
	st.Status = model.StatusNew
	if req.GroupID != nil {
		st.Status = model.StatusStudying // зачислен в группу — значит учится
	}

	var acc *repository.NewAccount
	if req.Account != nil {
		if acc, err = buildNewAccount(*req.Account, model.RoleStudent); err != nil {
			return nil, err
		}
	}

	id, err := s.students.CreateStudent(ctx, st, acc)
	if err != nil {
		return nil, err
	}
	return s.GetStudent(ctx, id)
}

func (s *enrollmentService) UpdateStudent(ctx context.Context, id int64, req dto.StudentRequest) (*dto.StudentResponse, error) {
	st, err := studentFromRequest(req, todayUTC())
	if err != nil {
		return nil, err
	}
	st.ID = id
	if err := s.students.UpdateStudent(ctx, st); err != nil {
		return nil, err
	}
	return s.GetStudent(ctx, id)
}

func (s *enrollmentService) ChangeEnrollment(ctx context.Context, id int64, req dto.EnrollmentRequest) (*dto.StudentResponse, error) {
	if !slices.Contains(studentStatuses, req.Status) {
		return nil, apperror.Validation("Статус учащегося: new, studying, graduated или expelled")
	}
	if err := s.requireGroup(ctx, req.GroupID); err != nil {
		return nil, err
	}
	if err := s.requireStaff(ctx, req.InstructorID, model.RoleInstructor, "Инструктор"); err != nil {
		return nil, err
	}
	err := s.students.SetEnrollment(ctx, id, model.Enrollment{
		GroupID: req.GroupID, InstructorID: req.InstructorID, VehicleID: req.VehicleID,
		Status: req.Status, AdmissionConfirmed: req.AdmissionConfirmed,
	})
	if err != nil {
		return nil, err
	}
	return s.GetStudent(ctx, id)
}

// ExpelStudent — «удаление» учащегося: на самом деле отчисление, карточка остаётся для истории.
func (s *enrollmentService) ExpelStudent(ctx context.Context, id int64) error {
	cur, err := s.students.GetStudent(ctx, id)
	if err != nil {
		return err
	}
	return s.students.SetEnrollment(ctx, id, model.Enrollment{
		GroupID: cur.GroupID, InstructorID: cur.InstructorID, VehicleID: cur.VehicleID,
		Status: model.StatusExpelled, AdmissionConfirmed: cur.AdmissionConfirmed,
	})
}

func (s *enrollmentService) CreateStudentAccount(ctx context.Context, id int64, req dto.AccountRequest) (*dto.StudentResponse, error) {
	cur, err := s.students.GetStudent(ctx, id)
	if err != nil {
		return nil, err
	}
	if cur.Status == model.StatusExpelled {
		return nil, apperror.Validation("Нельзя создать учётную запись отчисленному учащемуся")
	}
	if cur.AccountEmail != nil {
		return nil, apperror.ErrAccountExists
	}
	acc, err := buildNewAccount(req, model.RoleStudent)
	if err != nil {
		return nil, err
	}
	if err := s.students.CreateStudentAccount(ctx, id, *acc); err != nil {
		return nil, err
	}
	return s.GetStudent(ctx, id)
}

// ======================= Документы =======================

func (s *enrollmentService) ListStudentDocuments(ctx context.Context, studentID int64) ([]dto.DocumentResponse, error) {
	if _, err := s.students.GetStudent(ctx, studentID); err != nil {
		return nil, err
	}
	docs, err := s.students.ListDocuments(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.DocumentResponse, 0, len(docs))
	for _, d := range docs {
		out = append(out, toDocument(d))
	}
	return out, nil
}

func (s *enrollmentService) AddDocument(ctx context.Context, studentID int64, req dto.DocumentRequest) (*dto.DocumentResponse, error) {
	if _, err := s.students.GetStudent(ctx, studentID); err != nil {
		return nil, err
	}
	d, err := documentFromRequest(req)
	if err != nil {
		return nil, err
	}
	d.StudentID = studentID
	id, err := s.students.CreateDocument(ctx, d)
	if err != nil {
		return nil, err
	}
	d.ID = id
	resp := toDocument(d)
	return &resp, nil
}

func (s *enrollmentService) UpdateDocument(ctx context.Context, id int64, req dto.DocumentRequest) (*dto.DocumentResponse, error) {
	d, err := documentFromRequest(req)
	if err != nil {
		return nil, err
	}
	d.ID = id
	if err := s.students.UpdateDocument(ctx, d); err != nil {
		return nil, err
	}
	saved, err := s.students.GetDocument(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toDocument(*saved)
	return &resp, nil
}

func (s *enrollmentService) DeleteDocument(ctx context.Context, id int64) error {
	return s.students.DeleteDocument(ctx, id)
}

// ======================= Группы =======================

// teacherScope: для преподавателя возвращает id его карточки сотрудника (он видит только свои группы);
// для остальных — 0, то есть без ограничений.
func (s *enrollmentService) teacherScope(ctx context.Context, actor Actor) (int64, error) {
	if actor.Role != model.RoleTeacher {
		return 0, nil
	}
	u, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return 0, err
	}
	if u.EmployeeID == nil {
		return 0, apperror.ErrForbidden
	}
	return *u.EmployeeID, nil
}

func (s *enrollmentService) ListGroups(ctx context.Context, actor Actor, q dto.GroupListQuery) (*dto.Page[dto.GroupResponse], error) {
	if q.Status != "" && !slices.Contains(groupStatuses, q.Status) {
		return nil, apperror.Validation("Статус группы: studying, exam_prep или finished")
	}
	scope, err := s.teacherScope(ctx, actor)
	if err != nil {
		return nil, err
	}
	teacherID := q.TeacherID
	if scope != 0 {
		teacherID = scope // преподаватель не может запросить чужие группы
	}

	rows, err := s.training.ListGroups(ctx, repository.GroupFilter{Status: q.Status, TeacherID: teacherID})
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(strings.TrimSpace(q.Search))
	filtered := make([]model.GroupRow, 0, len(rows))
	for _, r := range rows {
		if needle == "" || strings.Contains(strings.ToLower(r.Name), needle) {
			filtered = append(filtered, r)
		}
	}

	chunk, total, p, sz := paginate(filtered, q.Page, q.PageSize)
	items := make([]dto.GroupResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, toGroupResponse(r))
	}
	return &dto.Page[dto.GroupResponse]{Items: items, Total: total, Page: p, PageSize: sz}, nil
}

// loadGroup находит группу и проверяет, что преподаватель смотрит именно свою.
func (s *enrollmentService) loadGroup(ctx context.Context, actor Actor, id int64) (*model.GroupRow, error) {
	scope, err := s.teacherScope(ctx, actor)
	if err != nil {
		return nil, err
	}
	g, err := s.training.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	if scope != 0 && (g.TeacherID == nil || *g.TeacherID != scope) {
		return nil, apperror.ErrForbidden
	}
	return g, nil
}

func (s *enrollmentService) GetGroup(ctx context.Context, actor Actor, id int64) (*dto.GroupResponse, error) {
	g, err := s.loadGroup(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	resp := toGroupResponse(*g)
	return &resp, nil
}

func (s *enrollmentService) GroupStudents(ctx context.Context, actor Actor, id int64, page, size int) (*dto.Page[dto.StudentResponse], error) {
	if _, err := s.loadGroup(ctx, actor, id); err != nil {
		return nil, err
	}
	rows, err := s.students.ListStudents(ctx, repository.StudentFilter{GroupID: id})
	if err != nil {
		return nil, err
	}
	// состав группы: отчисленные в списке не нужны
	active := make([]model.StudentRow, 0, len(rows))
	for _, r := range rows {
		if r.Status != model.StatusExpelled {
			active = append(active, r)
		}
	}
	return studentPage(active, "", page, size), nil
}

func (s *enrollmentService) CreateGroup(ctx context.Context, req dto.GroupRequest) (*dto.GroupResponse, error) {
	g, err := s.groupFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	id, err := s.training.CreateGroup(ctx, g)
	if err != nil {
		return nil, err
	}
	return s.GetGroup(ctx, Actor{Role: model.RoleAdmin}, id)
}

func (s *enrollmentService) UpdateGroup(ctx context.Context, id int64, req dto.GroupRequest) (*dto.GroupResponse, error) {
	g, err := s.groupFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	g.ID = id
	if err := s.training.UpdateGroup(ctx, g); err != nil {
		return nil, err
	}
	return s.GetGroup(ctx, Actor{Role: model.RoleAdmin}, id)
}

func (s *enrollmentService) DeleteGroup(ctx context.Context, id int64) error {
	return s.training.DeleteGroup(ctx, id)
}

// ======================= Проверки и преобразования =======================

func (s *enrollmentService) requireGroup(ctx context.Context, id *int64) error {
	if id == nil {
		return nil
	}
	if _, err := s.training.GetGroup(ctx, *id); err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			return apperror.Validation("Группа не найдена")
		}
		return err
	}
	return nil
}

// requireStaff: назначенный сотрудник должен существовать, работать и иметь нужную должность.
func (s *enrollmentService) requireStaff(ctx context.Context, id *int64, position, label string) error {
	if id == nil {
		return nil
	}
	e, err := s.users.GetEmployee(ctx, *id)
	if errors.Is(err, apperror.ErrNotFound) {
		return apperror.Validation(label + " не найден")
	}
	if err != nil {
		return err
	}
	if e.Position != position || e.Status != model.EmployeeActive {
		return apperror.Validation(label + " должен быть действующим сотрудником с подходящей должностью")
	}
	return nil
}

func (s *enrollmentService) groupFromRequest(ctx context.Context, req dto.GroupRequest) (model.Group, error) {
	name := strings.TrimSpace(req.Name)
	// значения по умолчанию — чтобы фронту не обязательно передавать всё
	if req.Category == "" {
		req.Category = "B"
	}
	if req.StudyForm == "" {
		req.StudyForm = "evening"
	}
	if req.Status == "" {
		req.Status = "studying"
	}
	if req.TheoryHoursTotal == 0 {
		req.TheoryHoursTotal = 134
	}
	if req.DrivingHoursTotal == 0 {
		req.DrivingHoursTotal = 56
	}

	switch {
	case name == "" || utf8.RuneCountInString(name) > 30:
		return model.Group{}, apperror.Validation("Название группы: от 1 до 30 символов")
	case !slices.Contains(categories, req.Category):
		return model.Group{}, apperror.Validation("Категория: A, B, C или D")
	case !slices.Contains(studyForms, req.StudyForm):
		return model.Group{}, apperror.Validation("Форма обучения: day, evening или weekend")
	case !slices.Contains(groupStatuses, req.Status):
		return model.Group{}, apperror.Validation("Статус группы: studying, exam_prep или finished")
	case req.TheoryHoursTotal < 1 || req.TheoryHoursTotal > 1000 ||
		req.DrivingHoursTotal < 1 || req.DrivingHoursTotal > 1000:
		return model.Group{}, apperror.Validation("Нормативы часов: от 1 до 1000")
	}

	start, err := time.Parse(dateLayout, strings.TrimSpace(req.StartDate))
	if err != nil {
		return model.Group{}, apperror.Validation("Дата начала в формате ГГГГ-ММ-ДД")
	}
	var end *string
	if e := strings.TrimSpace(req.PlannedEndDate); e != "" {
		t, err := time.Parse(dateLayout, e)
		if err != nil {
			return model.Group{}, apperror.Validation("Плановая дата окончания в формате ГГГГ-ММ-ДД")
		}
		if t.Before(start) {
			return model.Group{}, apperror.Validation("Окончание не может быть раньше начала")
		}
		end = &e
	}
	if err := s.requireStaff(ctx, req.TeacherID, model.RoleTeacher, "Преподаватель"); err != nil {
		return model.Group{}, err
	}

	return model.Group{
		Name: name, Branch: emptyToNil(strings.TrimSpace(req.Branch)), Category: req.Category,
		StudyForm: req.StudyForm, Status: req.Status, StartDate: start.Format(dateLayout), PlannedEndDate: end,
		TheoryHoursTotal: req.TheoryHoursTotal, DrivingHoursTotal: req.DrivingHoursTotal,
		TeacherID: req.TeacherID, SiteID: req.SiteID,
	}, nil
}

func studentFromRequest(req dto.StudentRequest, today time.Time) (model.Student, error) {
	last, first := strings.TrimSpace(req.LastName), strings.TrimSpace(req.FirstName)
	middle, phone := strings.TrimSpace(req.MiddleName), strings.TrimSpace(req.Phone)
	email, address := strings.ToLower(strings.TrimSpace(req.Email)), strings.TrimSpace(req.Address)
	birth := strings.TrimSpace(req.BirthDate)

	switch {
	case last == "" || first == "":
		return model.Student{}, apperror.Validation("Укажите фамилию и имя")
	case utf8.RuneCountInString(last) > 100 || utf8.RuneCountInString(first) > 100 ||
		utf8.RuneCountInString(middle) > 100:
		return model.Student{}, apperror.Validation("ФИО слишком длинное (максимум 100 символов)")
	case phone != "" && !phoneRe.MatchString(phone):
		return model.Student{}, apperror.Validation("Некорректный номер телефона")
	case utf8.RuneCountInString(address) > 255:
		return model.Student{}, apperror.Validation("Адрес слишком длинный (максимум 255 символов)")
	}
	if email != "" {
		if err := validateEmail(email); err != nil {
			return model.Student{}, err
		}
	}
	if birth != "" {
		bd, err := time.Parse(dateLayout, birth)
		if err != nil {
			return model.Student{}, apperror.Validation("Дата рождения в формате ГГГГ-ММ-ДД")
		}
		if bd.After(today) {
			return model.Student{}, apperror.Validation("Дата рождения не может быть в будущем")
		}
	}

	return model.Student{
		LastName: last, FirstName: first, MiddleName: emptyToNil(middle),
		BirthDate: emptyToNil(birth), Phone: emptyToNil(phone), Email: emptyToNil(email), Address: emptyToNil(address),
	}, nil
}

func documentFromRequest(req dto.DocumentRequest) (model.Document, error) {
	number := strings.TrimSpace(req.Number)
	issuedAt, validUntil := strings.TrimSpace(req.IssuedAt), strings.TrimSpace(req.ValidUntil)

	switch {
	case !slices.Contains(docTypes, req.Type):
		return model.Document{}, apperror.Validation("Тип документа: passport, medical или other")
	case number == "" || utf8.RuneCountInString(number) > 100:
		return model.Document{}, apperror.Validation("Укажите номер документа (до 100 символов)")
	case req.Type == model.DocMedical && validUntil == "":
		return model.Document{}, apperror.Validation("Для медицинской справки укажите срок действия")
	}

	var from, to time.Time
	var err error
	if issuedAt != "" {
		if from, err = time.Parse(dateLayout, issuedAt); err != nil {
			return model.Document{}, apperror.Validation("Дата выдачи в формате ГГГГ-ММ-ДД")
		}
	}
	if validUntil != "" {
		if to, err = time.Parse(dateLayout, validUntil); err != nil {
			return model.Document{}, apperror.Validation("Срок действия в формате ГГГГ-ММ-ДД")
		}
	}
	if issuedAt != "" && validUntil != "" && to.Before(from) {
		return model.Document{}, apperror.Validation("Срок действия не может быть раньше даты выдачи")
	}

	return model.Document{
		DocType: req.Type, Number: number, IssuedAt: emptyToNil(issuedAt),
		IssuedBy: emptyToNil(strings.TrimSpace(req.IssuedBy)), ValidUntil: emptyToNil(validUntil),
	}, nil
}

func toDocument(d model.Document) dto.DocumentResponse {
	return dto.DocumentResponse{
		ID: d.ID, Type: d.DocType, Number: d.Number,
		IssuedAt: d.IssuedAt, IssuedBy: d.IssuedBy, ValidUntil: d.ValidUntil,
	}
}

func toStudentResponse(r model.StudentRow, today time.Time) dto.StudentResponse {
	resp := dto.StudentResponse{
		ID: r.ID, LastName: r.LastName, FirstName: r.FirstName, MiddleName: r.MiddleName,
		FullName:  fullName(r.LastName, r.FirstName, r.MiddleName),
		ShortName: shortName(r.LastName, r.FirstName, r.MiddleName),
		BirthDate: r.BirthDate, Phone: r.Phone, Email: r.Email, Address: r.Address,
		Status: r.Status, AdmissionConfirmed: r.AdmissionConfirmed, RegisteredAt: r.RegisteredAt,
		ContractNumber: r.ContractNumber,
	}
	if r.BirthDate != nil {
		if bd, err := time.Parse(dateLayout, *r.BirthDate); err == nil {
			age := ageOn(bd, today)
			resp.Age = &age
		}
	}
	if r.GroupID != nil && r.GroupName != nil {
		resp.Group = &dto.RefResponse{ID: *r.GroupID, Name: *r.GroupName}
	}
	if r.InstructorID != nil && r.InstructorLast != nil {
		resp.Instructor = &dto.RefResponse{
			ID:   *r.InstructorID,
			Name: shortName(*r.InstructorLast, deref(r.InstructorFirst), r.InstructorMiddle),
		}
	}
	if r.VehicleID != nil && r.VehiclePlate != nil {
		resp.Vehicle = &dto.VehicleRef{
			ID:    *r.VehicleID,
			Model: strings.TrimSpace(deref(r.VehicleBrand) + " " + deref(r.VehicleModel)),
			Plate: *r.VehiclePlate,
		}
	}
	if r.AccountEmail != nil {
		resp.Account = &dto.AccountInfo{Email: *r.AccountEmail, Status: deref(r.AccountStatus)}
	}
	return resp
}

func toGroupResponse(r model.GroupRow) dto.GroupResponse {
	resp := dto.GroupResponse{
		ID: r.ID, Name: r.Name, Branch: r.Branch, Category: r.Category, StudyForm: r.StudyForm,
		Status: r.Status, StartDate: r.StartDate, PlannedEndDate: r.PlannedEndDate,
		TheoryHoursTotal: r.TheoryHoursTotal, DrivingHoursTotal: r.DrivingHoursTotal,
		StudentsCount: r.StudentsCount,
		Progress: dto.GroupProgress{
			TheoryHoursDone:  r.TheoryHoursDone,
			TheoryHoursTotal: r.TheoryHoursTotal,
			TheoryPercent:    percentOf(r.TheoryHoursDone, r.TheoryHoursTotal),
		},
		AvgAttendance: r.AvgAttendance,
	}
	if r.TeacherID != nil && r.TeacherLast != nil {
		resp.Teacher = &dto.RefResponse{
			ID:   *r.TeacherID,
			Name: shortName(*r.TeacherLast, deref(r.TeacherFirst), r.TeacherMiddle),
		}
	}
	if r.SiteID != nil && r.SiteName != nil {
		resp.Site = &dto.RefResponse{ID: *r.SiteID, Name: *r.SiteName}
	}
	return resp
}
