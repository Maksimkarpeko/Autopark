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
)

var (
	vehicleStatuses = []string{"active", "maintenance", "retired"}
	transmissions   = []string{"manual", "auto"}
)

// IFleetService — «FleetService (Автопарк)»: автомобили, ТО, учебные площадки.
type IFleetService interface {
	ListVehicles(ctx context.Context, q dto.VehicleListQuery) (*dto.Page[dto.VehicleResponse], error)
	GetVehicle(ctx context.Context, id int64) (*dto.VehicleResponse, error)
	CreateVehicle(ctx context.Context, req dto.VehicleRequest) (*dto.VehicleResponse, error)
	UpdateVehicle(ctx context.Context, id int64, req dto.VehicleRequest) (*dto.VehicleResponse, error)
	ChangeStatus(ctx context.Context, id int64, status string) (*dto.VehicleResponse, error)
	Retire(ctx context.Context, id int64) error

	ListMaintenance(ctx context.Context, vehicleID int64) ([]dto.MaintenanceResponse, error)
	AddMaintenance(ctx context.Context, actor Actor, vehicleID int64, req dto.MaintenanceRequest) (*dto.MaintenanceResponse, error)
	DeleteMaintenance(ctx context.Context, id int64) error

	ListSites(ctx context.Context, search string, page, size int) (*dto.Page[dto.SiteResponse], error)
	GetSite(ctx context.Context, id int64) (*dto.SiteResponse, error)
	CreateSite(ctx context.Context, req dto.SiteRequest) (*dto.SiteResponse, error)
	UpdateSite(ctx context.Context, id int64, req dto.SiteRequest) (*dto.SiteResponse, error)
	DeleteSite(ctx context.Context, id int64) error
}

type fleetService struct {
	vehicles repository.IVehicleRepo
	users    repository.IUserRepo
}

func NewFleetService(vehicles repository.IVehicleRepo, users repository.IUserRepo) IFleetService {
	return &fleetService{vehicles: vehicles, users: users}
}

// ======================= Автомобили =======================

func (s *fleetService) ListVehicles(ctx context.Context, q dto.VehicleListQuery) (*dto.Page[dto.VehicleResponse], error) {
	if q.Status != "" && !slices.Contains(vehicleStatuses, q.Status) {
		return nil, apperror.Validation("Статус автомобиля: active, maintenance или retired")
	}
	if q.Transmission != "" && !slices.Contains(transmissions, q.Transmission) {
		return nil, apperror.Validation("Коробка передач: manual или auto")
	}

	rows, err := s.vehicles.ListVehicles(ctx, repository.VehicleFilter{
		Status: q.Status, Transmission: q.Transmission, EmployeeID: q.InstructorID,
	})
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(strings.TrimSpace(q.Search))
	filtered := make([]model.VehicleRow, 0, len(rows))
	for _, r := range rows {
		hay := strings.ToLower(r.Brand + " " + r.Model + " " + r.Plate)
		if needle == "" || strings.Contains(hay, needle) {
			filtered = append(filtered, r)
		}
	}

	chunk, total, p, sz := paginate(filtered, q.Page, q.PageSize)
	today := time.Now().Format(dateLayout)
	items := make([]dto.VehicleResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, toVehicleResponse(r, today))
	}
	return &dto.Page[dto.VehicleResponse]{Items: items, Total: total, Page: p, PageSize: sz}, nil
}

func (s *fleetService) GetVehicle(ctx context.Context, id int64) (*dto.VehicleResponse, error) {
	row, err := s.vehicles.GetVehicle(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toVehicleResponse(*row, time.Now().Format(dateLayout))
	return &resp, nil
}

func (s *fleetService) CreateVehicle(ctx context.Context, req dto.VehicleRequest) (*dto.VehicleResponse, error) {
	v, err := s.vehicleFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	id, err := s.vehicles.CreateVehicle(ctx, v)
	if err != nil {
		return nil, err
	}
	return s.GetVehicle(ctx, id)
}

func (s *fleetService) UpdateVehicle(ctx context.Context, id int64, req dto.VehicleRequest) (*dto.VehicleResponse, error) {
	v, err := s.vehicleFromRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	v.ID = id
	if err := s.vehicles.UpdateVehicle(ctx, v); err != nil {
		return nil, err
	}
	return s.GetVehicle(ctx, id)
}

func (s *fleetService) ChangeStatus(ctx context.Context, id int64, status string) (*dto.VehicleResponse, error) {
	if !slices.Contains(vehicleStatuses, status) {
		return nil, apperror.Validation("Статус автомобиля: active, maintenance или retired")
	}
	cur, err := s.vehicles.GetVehicle(ctx, id)
	if err != nil {
		return nil, err
	}

	// Убрать автомобиль из работы можно, только если он никому не нужен
	if status != cur.Status && status != "active" {
		planned, students, err := s.vehicles.VehicleUsage(ctx, id, time.Now().Format(dateLayout))
		if err != nil {
			return nil, err
		}
		if planned > 0 || (status == "retired" && students > 0) {
			return nil, apperror.ErrVehicleBusy
		}
	}

	if err := s.vehicles.SetVehicleStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return s.GetVehicle(ctx, id)
}

// Retire — «удаление» автомобиля: списание, запись остаётся для истории.
func (s *fleetService) Retire(ctx context.Context, id int64) error {
	_, err := s.ChangeStatus(ctx, id, "retired")
	return err
}

// ======================= Техобслуживание =======================

func (s *fleetService) ListMaintenance(ctx context.Context, vehicleID int64) ([]dto.MaintenanceResponse, error) {
	if _, err := s.vehicles.GetVehicle(ctx, vehicleID); err != nil {
		return nil, err
	}
	rows, err := s.vehicles.ListMaintenance(ctx, vehicleID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.MaintenanceResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toMaintenance(r))
	}
	return out, nil
}

func (s *fleetService) AddMaintenance(ctx context.Context, actor Actor, vehicleID int64, req dto.MaintenanceRequest) (*dto.MaintenanceResponse, error) {
	if _, err := s.vehicles.GetVehicle(ctx, vehicleID); err != nil {
		return nil, err
	}
	m, err := maintenanceFromRequest(req)
	if err != nil {
		return nil, err
	}
	m.VehicleID = vehicleID

	// кто выполнил — берём из токена (у администратора без карточки сотрудника будет пусто)
	u, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	m.EmployeeID = u.EmployeeID

	id, err := s.vehicles.AddMaintenance(ctx, m)
	if err != nil {
		return nil, err
	}

	rows, err := s.vehicles.ListMaintenance(ctx, vehicleID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ID == id {
			resp := toMaintenance(r)
			return &resp, nil
		}
	}
	return nil, apperror.ErrNotFound
}

func (s *fleetService) DeleteMaintenance(ctx context.Context, id int64) error {
	return s.vehicles.DeleteMaintenance(ctx, id)
}

// ======================= Площадки =======================

func (s *fleetService) ListSites(ctx context.Context, search string, page, size int) (*dto.Page[dto.SiteResponse], error) {
	rows, err := s.vehicles.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	needle := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]model.TrainingSite, 0, len(rows))
	for _, r := range rows {
		if needle == "" || strings.Contains(strings.ToLower(r.Name+" "+deref(r.Address)), needle) {
			filtered = append(filtered, r)
		}
	}
	chunk, total, p, sz := paginate(filtered, page, size)
	items := make([]dto.SiteResponse, 0, len(chunk))
	for _, r := range chunk {
		items = append(items, dto.SiteResponse{ID: r.ID, Name: r.Name, Address: r.Address})
	}
	return &dto.Page[dto.SiteResponse]{Items: items, Total: total, Page: p, PageSize: sz}, nil
}

func (s *fleetService) GetSite(ctx context.Context, id int64) (*dto.SiteResponse, error) {
	site, err := s.vehicles.GetSite(ctx, id)
	if err != nil {
		return nil, err
	}
	return &dto.SiteResponse{ID: site.ID, Name: site.Name, Address: site.Address}, nil
}

func (s *fleetService) CreateSite(ctx context.Context, req dto.SiteRequest) (*dto.SiteResponse, error) {
	site, err := siteFromRequest(req)
	if err != nil {
		return nil, err
	}
	id, err := s.vehicles.CreateSite(ctx, site)
	if err != nil {
		return nil, err
	}
	return s.GetSite(ctx, id)
}

func (s *fleetService) UpdateSite(ctx context.Context, id int64, req dto.SiteRequest) (*dto.SiteResponse, error) {
	site, err := siteFromRequest(req)
	if err != nil {
		return nil, err
	}
	site.ID = id
	if err := s.vehicles.UpdateSite(ctx, site); err != nil {
		return nil, err
	}
	return s.GetSite(ctx, id)
}

func (s *fleetService) DeleteSite(ctx context.Context, id int64) error {
	return s.vehicles.DeleteSite(ctx, id)
}

// ======================= Проверки и преобразования =======================

func (s *fleetService) vehicleFromRequest(ctx context.Context, req dto.VehicleRequest) (model.Vehicle, error) {
	brand, vmodel := strings.TrimSpace(req.Brand), strings.TrimSpace(req.Model)
	plate, note := strings.TrimSpace(req.Plate), strings.TrimSpace(req.Note)
	if req.Transmission == "" {
		req.Transmission = "manual"
	}
	if req.Category == "" {
		req.Category = "B"
	}

	switch {
	case brand == "" || vmodel == "" || utf8.RuneCountInString(brand) > 50 || utf8.RuneCountInString(vmodel) > 50:
		return model.Vehicle{}, apperror.Validation("Марка и модель: от 1 до 50 символов")
	case plate == "" || utf8.RuneCountInString(plate) > 20:
		return model.Vehicle{}, apperror.Validation("Государственный номер: от 1 до 20 символов")
	case !slices.Contains(transmissions, req.Transmission):
		return model.Vehicle{}, apperror.Validation("Коробка передач: manual или auto")
	case !slices.Contains(categories, req.Category):
		return model.Vehicle{}, apperror.Validation("Категория: A, B, C или D")
	case req.Year != nil && (*req.Year < 1980 || *req.Year > time.Now().Year()+1):
		return model.Vehicle{}, apperror.Validation("Некорректный год выпуска")
	case utf8.RuneCountInString(note) > 255:
		return model.Vehicle{}, apperror.Validation("Примечание слишком длинное (максимум 255 символов)")
	}
	if err := checkEmployee(ctx, s.users, req.InstructorID, model.RoleInstructor, "Инструктор"); err != nil {
		return model.Vehicle{}, err
	}

	return model.Vehicle{
		EmployeeID: req.InstructorID, Brand: brand, Model: vmodel, Plate: plate, Year: req.Year,
		Transmission: req.Transmission, Category: req.Category, Note: emptyToNil(note),
	}, nil
}

func maintenanceFromRequest(req dto.MaintenanceRequest) (model.Maintenance, error) {
	kind := strings.TrimSpace(req.Kind)
	performedAt, nextDue := strings.TrimSpace(req.PerformedAt), strings.TrimSpace(req.NextDueAt)

	if kind == "" || utf8.RuneCountInString(kind) > 100 {
		return model.Maintenance{}, apperror.Validation("Вид обслуживания: от 1 до 100 символов")
	}
	done, err := time.Parse(dateLayout, performedAt)
	if err != nil {
		return model.Maintenance{}, apperror.Validation("Дата обслуживания в формате ГГГГ-ММ-ДД")
	}
	if done.After(todayUTC()) {
		return model.Maintenance{}, apperror.Validation("Дата обслуживания не может быть в будущем")
	}
	if nextDue != "" {
		next, err := time.Parse(dateLayout, nextDue)
		if err != nil {
			return model.Maintenance{}, apperror.Validation("Срок следующего ТО в формате ГГГГ-ММ-ДД")
		}
		if next.Before(done) {
			return model.Maintenance{}, apperror.Validation("Следующее ТО не может быть раньше выполненного")
		}
	}
	if req.Mileage != nil && (*req.Mileage < 0 || *req.Mileage > 2_000_000) {
		return model.Maintenance{}, apperror.Validation("Пробег: от 0 до 2 000 000 км")
	}

	return model.Maintenance{
		Kind: kind, PerformedAt: performedAt, NextDueAt: emptyToNil(nextDue),
		Mileage: req.Mileage, Note: emptyToNil(strings.TrimSpace(req.Note)),
	}, nil
}

func siteFromRequest(req dto.SiteRequest) (model.TrainingSite, error) {
	name, address := strings.TrimSpace(req.Name), strings.TrimSpace(req.Address)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return model.TrainingSite{}, apperror.Validation("Название площадки: от 1 до 100 символов")
	}
	if utf8.RuneCountInString(address) > 255 {
		return model.TrainingSite{}, apperror.Validation("Адрес слишком длинный (максимум 255 символов)")
	}
	return model.TrainingSite{Name: name, Address: emptyToNil(address)}, nil
}

func toVehicleResponse(r model.VehicleRow, today string) dto.VehicleResponse {
	resp := dto.VehicleResponse{
		ID: r.ID, Brand: r.Brand, Model: r.Model, Title: strings.TrimSpace(r.Brand + " " + r.Model),
		Plate: r.Plate, Year: r.Year, Transmission: r.Transmission, Category: r.Category,
		Note: r.Note, Status: r.Status, LastService: r.LastService, NextServiceDue: r.NextServiceDue,
	}
	if r.EmployeeID != nil && r.InstructorLast != nil {
		resp.Instructor = &dto.RefResponse{
			ID:   *r.EmployeeID,
			Name: shortName(*r.InstructorLast, deref(r.InstructorFirst), r.InstructorMiddle),
		}
	}
	// даты в формате ГГГГ-ММ-ДД сравниваются как обычные строки
	resp.ServiceOverdue = r.NextServiceDue != nil && *r.NextServiceDue < today
	return resp
}

func toMaintenance(r model.MaintenanceRow) dto.MaintenanceResponse {
	resp := dto.MaintenanceResponse{
		ID: r.ID, VehicleID: r.VehicleID, Kind: r.Kind, PerformedAt: r.PerformedAt,
		NextDueAt: r.NextDueAt, Mileage: r.Mileage, Note: r.Note,
	}
	if r.EmployeeID != nil && r.PerformerLast != nil {
		resp.PerformedBy = &dto.RefResponse{
			ID:   *r.EmployeeID,
			Name: shortName(*r.PerformerLast, deref(r.PerformerFirst), r.PerformerMiddle),
		}
	}
	return resp
}
