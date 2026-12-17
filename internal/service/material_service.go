package service

import (
	"context"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

// IMaterialService — «Материалы и автомобили»: склад, списания и отчёты.
type IMaterialService interface {
	ListMaterials(ctx context.Context, actor Actor, q dto.MaterialListQuery) (*dto.MaterialPage, error)
	GetMaterial(ctx context.Context, actor Actor, id int64) (*dto.MaterialResponse, error)
	CreateMaterial(ctx context.Context, actor Actor, req dto.MaterialRequest) (*dto.MaterialResponse, error)
	UpdateMaterial(ctx context.Context, actor Actor, id int64, req dto.MaterialRequest) (*dto.MaterialResponse, error)

	CreateUsage(ctx context.Context, actor Actor, req dto.MaterialUsageRequest) (*dto.MaterialUsageResponse, error)
	ListUsage(ctx context.Context, actor Actor, q dto.MaterialUsageQuery) (*dto.MaterialUsagePage, error)

	Report(ctx context.Context, actor Actor, from, to string) (*dto.MaterialReportResponse, error)
	VehicleUtilization(ctx context.Context, actor Actor, from, to string) (*dto.VehicleUtilizationResponse, error)
}

type materialService struct {
	materials repository.IMaterialRepo
	users     repository.IUserRepo
}

func NewMaterialService(materials repository.IMaterialRepo, users repository.IUserRepo) IMaterialService {
	return &materialService{materials: materials, users: users}
}

// materialAllow — роль из токена должна быть в списке разрешённых.
func materialAllow(actor Actor, roles ...string) error {
	if slices.Contains(roles, actor.Role) {
		return nil
	}
	return apperror.ErrForbidden
}

var materialReadRoles = []string{model.RoleAdmin, model.RoleInstructor, model.RoleMechanic}

// actorEmployee — карточка сотрудника пользователя; required=false допустима для админа без карточки.
func (s *materialService) actorEmployee(ctx context.Context, actor Actor, required bool) (*int64, error) {
	u, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if u.EmployeeID == nil {
		if required {
			return nil, apperror.ErrForbidden
		}
		return nil, nil
	}
	return u.EmployeeID, nil
}

// ======================= Материалы =======================

func (s *materialService) ListMaterials(ctx context.Context, actor Actor, q dto.MaterialListQuery) (*dto.MaterialPage, error) {
	if err := materialAllow(actor, materialReadRoles...); err != nil {
		return nil, err
	}
	rows, err := s.materials.ListMaterials(ctx)
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(strings.TrimSpace(q.Search))
	filtered := make([]model.MaterialRow, 0, len(rows))
	for _, r := range rows {
		if needle == "" || strings.Contains(strings.ToLower(r.Name), needle) {
			filtered = append(filtered, r)
		}
	}

	chunk, total, p, sz := paginate(filtered, q.Page, q.PageSize)
	items := make([]dto.MaterialResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, toMaterialResponse(r))
	}
	return &dto.MaterialPage{Items: items, Total: total, Page: p, PageSize: sz}, nil
}

func (s *materialService) GetMaterial(ctx context.Context, actor Actor, id int64) (*dto.MaterialResponse, error) {
	if err := materialAllow(actor, materialReadRoles...); err != nil {
		return nil, err
	}
	row, err := s.materials.GetMaterial(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toMaterialResponse(*row)
	return &resp, nil
}

func (s *materialService) CreateMaterial(ctx context.Context, actor Actor, req dto.MaterialRequest) (*dto.MaterialResponse, error) {
	if err := materialAllow(actor, model.RoleAdmin); err != nil {
		return nil, err
	}
	m, err := materialFromRequest(req)
	if err != nil {
		return nil, err
	}
	id, err := s.materials.CreateMaterial(ctx, m)
	if err != nil {
		return nil, err
	}
	return s.GetMaterial(ctx, actor, id)
}

func (s *materialService) UpdateMaterial(ctx context.Context, actor Actor, id int64, req dto.MaterialRequest) (*dto.MaterialResponse, error) {
	if err := materialAllow(actor, model.RoleAdmin); err != nil {
		return nil, err
	}
	m, err := materialFromRequest(req)
	if err != nil {
		return nil, err
	}
	m.ID = id
	if err := s.materials.UpdateMaterial(ctx, m); err != nil {
		return nil, err
	}
	return s.GetMaterial(ctx, actor, id)
}

// ======================= Расход материалов =======================

func (s *materialService) CreateUsage(ctx context.Context, actor Actor, req dto.MaterialUsageRequest) (*dto.MaterialUsageResponse, error) {
	if err := materialAllow(actor, model.RoleAdmin, model.RoleInstructor, model.RoleMechanic); err != nil {
		return nil, err
	}
	if req.MaterialID <= 0 {
		return nil, apperror.Validation("Укажите материал")
	}
	if _, err := s.materials.GetMaterial(ctx, req.MaterialID); err != nil {
		return nil, err
	}

	u, err := s.usageFromRequest(ctx, actor, req)
	if err != nil {
		return nil, err
	}
	id, err := s.materials.CreateUsage(ctx, u)
	if err != nil {
		return nil, err
	}
	row, err := s.materials.GetUsage(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toUsageResponse(*row)
	return &resp, nil
}

func (s *materialService) ListUsage(ctx context.Context, actor Actor, q dto.MaterialUsageQuery) (*dto.MaterialUsagePage, error) {
	if err := materialAllow(actor, model.RoleAdmin, model.RoleInstructor, model.RoleMechanic); err != nil {
		return nil, err
	}
	from, to, err := materialPeriod(q.From, q.To)
	if err != nil {
		return nil, err
	}

	f := repository.MaterialUsageFilter{From: from, To: to, MaterialID: q.MaterialID, VehicleID: q.VehicleID}
	if actor.Role == model.RoleInstructor {
		// инструктор видит только свои списания
		emp, err := s.actorEmployee(ctx, actor, true)
		if err != nil {
			return nil, err
		}
		f.EmployeeID = *emp
	}

	rows, err := s.materials.ListUsage(ctx, f)
	if err != nil {
		return nil, err
	}
	chunk, total, p, sz := paginate(rows, q.Page, q.PageSize)
	items := make([]dto.MaterialUsageResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, toUsageResponse(r))
	}
	return &dto.MaterialUsagePage{Items: items, Total: total, Page: p, PageSize: sz}, nil
}

// ======================= Отчёты =======================

func (s *materialService) Report(ctx context.Context, actor Actor, from, to string) (*dto.MaterialReportResponse, error) {
	if err := materialAllow(actor, model.RoleAdmin, model.RoleMechanic); err != nil {
		return nil, err
	}
	from, to, err := materialPeriod(from, to)
	if err != nil {
		return nil, err
	}
	rows, err := s.materials.Report(ctx, from, to)
	if err != nil {
		return nil, err
	}

	items := make([]dto.MaterialReportItem, 0, len(rows))
	var totalUsed float64
	for _, r := range rows {
		totalUsed += r.Used
		items = append(items, dto.MaterialReportItem{
			MaterialID: r.MaterialID, Name: r.Name, Unit: r.Unit,
			OpeningBalance: r.Stock + r.Used, Used: r.Used,
			EndingBalance: r.Stock, MinStock: r.MinStock,
		})
	}
	return &dto.MaterialReportResponse{From: from, To: to, Items: items, TotalUsed: totalUsed}, nil
}

func (s *materialService) VehicleUtilization(ctx context.Context, actor Actor, from, to string) (*dto.VehicleUtilizationResponse, error) {
	if err := materialAllow(actor, model.RoleAdmin, model.RoleMechanic); err != nil {
		return nil, err
	}
	from, to, err := materialPeriod(from, to)
	if err != nil {
		return nil, err
	}
	rows, err := s.materials.VehicleUtilization(ctx, from, to)
	if err != nil {
		return nil, err
	}

	items := make([]dto.VehicleUtilizationItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toUtilizationItem(r, from, to))
	}
	return &dto.VehicleUtilizationResponse{From: from, To: to, Items: items}, nil
}

// ======================= Проверки и преобразования =======================

func materialFromRequest(req dto.MaterialRequest) (model.Material, error) {
	name, note := strings.TrimSpace(req.Name), strings.TrimSpace(req.Note)
	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = "шт"
	}
	switch {
	case name == "" || utf8.RuneCountInString(name) > 100:
		return model.Material{}, apperror.Validation("Название материала: от 1 до 100 символов")
	case utf8.RuneCountInString(unit) > 20:
		return model.Material{}, apperror.Validation("Единица измерения: не более 20 символов")
	case req.Stock < 0 || req.MinStock < 0 || math.IsNaN(req.Stock) || math.IsNaN(req.MinStock) ||
		math.IsInf(req.Stock, 0) || math.IsInf(req.MinStock, 0):
		return model.Material{}, apperror.Validation("Остатки не могут быть отрицательными")
	case utf8.RuneCountInString(note) > 255:
		return model.Material{}, apperror.Validation("Примечание слишком длинное (максимум 255 символов)")
	}
	return model.Material{
		Name: name, Unit: unit, Stock: req.Stock, MinStock: req.MinStock, Note: emptyToNil(note),
	}, nil
}

func (s *materialService) usageFromRequest(ctx context.Context, actor Actor, req dto.MaterialUsageRequest) (model.MaterialUsage, error) {
	if req.MaterialID <= 0 {
		return model.MaterialUsage{}, apperror.Validation("Укажите материал")
	}
	if req.Amount <= 0 || math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount > 1_000_000_000 {
		return model.MaterialUsage{}, apperror.Validation("Количество должно быть положительным числом")
	}
	note := strings.TrimSpace(req.Note)
	if utf8.RuneCountInString(note) > 255 {
		return model.MaterialUsage{}, apperror.Validation("Примечание слишком длинное (максимум 255 символов)")
	}
	usedAt, err := materialDate(req.UsedAt, todayUTC())
	if err != nil {
		return model.MaterialUsage{}, err
	}

	// Инструктор и механик обязательно имеют карточку сотрудника; у админа её может не быть.
	employee, err := s.actorEmployee(ctx, actor, actor.Role != model.RoleAdmin)
	if err != nil {
		return model.MaterialUsage{}, err
	}
	if actor.Role == model.RoleInstructor && req.VehicleID == nil {
		return model.MaterialUsage{}, apperror.Validation("Инструктор должен указать автомобиль")
	}

	return model.MaterialUsage{
		MaterialID: req.MaterialID, VehicleID: req.VehicleID, EmployeeID: employee,
		Amount: req.Amount, Note: emptyToNil(note), UsedAt: usedAt,
	}, nil
}

// materialDate: пустая строка — сегодня, иначе ГГГГ-ММ-ДД и не в будущем.
func materialDate(s string, today time.Time) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return today.Format(dateLayout), nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil || t.Format(dateLayout) != s {
		return "", apperror.Validation("Дата в формате ГГГГ-ММ-ДД")
	}
	if t.After(today) {
		return "", apperror.Validation("Дата не может быть в будущем")
	}
	return s, nil
}

// materialPeriod: даты отчёта необязательны, но должны быть корректными и упорядоченными.
func materialPeriod(from, to string) (string, string, error) {
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	for _, d := range []string{from, to} {
		if d == "" {
			continue
		}
		if _, err := time.Parse(dateLayout, d); err != nil {
			return "", "", apperror.Validation("Даты в формате ГГГГ-ММ-ДД")
		}
	}
	if from != "" && to != "" && from > to { // ISO-даты сравниваются как строки
		return "", "", apperror.Validation("Дата «от» не может быть позже даты «до»")
	}
	return from, to, nil
}

// materialUsagePercent: ёмкость периода = календарные дни × 8 академических часов в смену.
// Если период не задан — 0 (считать не за чем). Перегрузка может давать больше 100.
func materialUsagePercent(planned float64, from, to string) int {
	if from == "" || to == "" {
		return 0
	}
	f, errF := time.Parse(dateLayout, from)
	t, errT := time.Parse(dateLayout, to)
	if errF != nil || errT != nil {
		return 0
	}
	days := int(t.Sub(f).Hours()/24) + 1
	if days <= 0 {
		return 0
	}
	return int(math.Round(planned * 100 / (float64(days) * 8)))
}

func toMaterialResponse(m model.MaterialRow) dto.MaterialResponse {
	return dto.MaterialResponse{
		ID: m.ID, Name: m.Name, Unit: m.Unit, Stock: m.Stock, MinStock: m.MinStock, Note: m.Note,
		LowStock: m.Stock < m.MinStock, UsedTotal: m.UsedTotal,
	}
}

func toUsageResponse(u model.MaterialUsageRow) dto.MaterialUsageResponse {
	resp := dto.MaterialUsageResponse{
		ID: u.ID, MaterialID: u.MaterialID, MaterialName: u.MaterialName,
		VehicleID: u.VehicleID, VehiclePlate: u.VehiclePlate, EmployeeID: u.EmployeeID,
		Amount: u.Amount, Note: u.Note, UsedAt: u.UsedAt, CreatedAt: u.CreatedAt,
	}
	if u.EmployeeID != nil && u.EmployeeLast != nil {
		name := shortName(*u.EmployeeLast, deref(u.EmployeeFirst), u.EmployeeMiddle)
		resp.EmployeeName = &name
	}
	return resp
}

func toUtilizationItem(r model.VehicleUtilizationRow, from, to string) dto.VehicleUtilizationItem {
	item := dto.VehicleUtilizationItem{
		VehicleID: r.VehicleID, Plate: r.Plate,
		Model: strings.TrimSpace(r.Brand + " " + r.Model), Status: r.Status,
		LessonsCount: r.LessonsCount, PlannedHours: r.PlannedHours, DoneHours: r.DoneHours,
		UsagePercent: materialUsagePercent(r.PlannedHours, from, to),
		Available:    r.Status == "active",
	}
	if r.InstructorLast != nil {
		name := shortName(*r.InstructorLast, deref(r.InstructorFirst), r.InstructorMiddle)
		item.InstructorName = &name
	}
	return item
}
