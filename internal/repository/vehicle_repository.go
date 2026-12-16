package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

type VehicleFilter struct {
	Status       string // "" — любой
	Transmission string // "" — любая
	EmployeeID   int64  // 0 — любой инструктор
}

type IVehicleRepo interface {
	ListVehicles(ctx context.Context, f VehicleFilter) ([]model.VehicleRow, error)
	GetVehicle(ctx context.Context, id int64) (*model.VehicleRow, error)
	CreateVehicle(ctx context.Context, v model.Vehicle) (int64, error)
	UpdateVehicle(ctx context.Context, v model.Vehicle) error // всё, кроме статуса
	SetVehicleStatus(ctx context.Context, id int64, status string) error
	// VehicleUsage: сколько занятий впереди и сколько действующих учащихся закреплено за автомобилем
	VehicleUsage(ctx context.Context, id int64, today string) (plannedLessons, students int, err error)

	ListMaintenance(ctx context.Context, vehicleID int64) ([]model.MaintenanceRow, error)
	AddMaintenance(ctx context.Context, m model.Maintenance) (int64, error)
	DeleteMaintenance(ctx context.Context, id int64) error

	ListSites(ctx context.Context) ([]model.TrainingSite, error)
	GetSite(ctx context.Context, id int64) (*model.TrainingSite, error)
	CreateSite(ctx context.Context, s model.TrainingSite) (int64, error)
	UpdateSite(ctx context.Context, s model.TrainingSite) error
	DeleteSite(ctx context.Context, id int64) error
}

type vehicleRepo struct {
	db *sql.DB
}

func NewVehicleRepo(db *sql.DB) IVehicleRepo {
	return &vehicleRepo{db: db}
}

// ---------- Автомобили ----------

const vehicleSelect = `
SELECT v.id, v.employee_id, v.brand, v.model, v.plate, v.year, v.transmission, v.category, v.note, v.status,
       e.last_name, e.first_name, e.middle_name,
       (SELECT MAX(performed_at) FROM vehicle_maintenance WHERE vehicle_id = v.id),
       (SELECT next_due_at FROM vehicle_maintenance WHERE vehicle_id = v.id
         ORDER BY performed_at DESC, id DESC LIMIT 1)
FROM vehicles v
LEFT JOIN employees e ON e.id = v.employee_id`

func scanVehicle(sc interface{ Scan(dest ...any) error }) (model.VehicleRow, error) {
	var v model.VehicleRow
	err := sc.Scan(
		&v.ID, &v.EmployeeID, &v.Brand, &v.Model, &v.Plate, &v.Year, &v.Transmission, &v.Category, &v.Note, &v.Status,
		&v.InstructorLast, &v.InstructorFirst, &v.InstructorMiddle,
		&v.LastService, &v.NextServiceDue,
	)
	return v, err
}

func (r *vehicleRepo) ListVehicles(ctx context.Context, f VehicleFilter) ([]model.VehicleRow, error) {
	rows, err := r.db.QueryContext(ctx, vehicleSelect+`
WHERE (@st = '' OR v.status = @st) AND (@tr = '' OR v.transmission = @tr)
  AND (@eid = 0 OR v.employee_id = @eid)
ORDER BY v.brand, v.model`,
		sql.Named("st", f.Status), sql.Named("tr", f.Transmission), sql.Named("eid", f.EmployeeID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.VehicleRow
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *vehicleRepo) GetVehicle(ctx context.Context, id int64) (*model.VehicleRow, error) {
	v, err := scanVehicle(r.db.QueryRowContext(ctx, vehicleSelect+` WHERE v.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *vehicleRepo) CreateVehicle(ctx context.Context, v model.Vehicle) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO vehicles (employee_id, brand, model, plate, year, transmission, category, note)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		v.EmployeeID, v.Brand, v.Model, v.Plate, v.Year, v.Transmission, v.Category, v.Note)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *vehicleRepo) UpdateVehicle(ctx context.Context, v model.Vehicle) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE vehicles SET employee_id = ?, brand = ?, model = ?, plate = ?, year = ?,
		        transmission = ?, category = ?, note = ?
		 WHERE id = ?`,
		v.EmployeeID, v.Brand, v.Model, v.Plate, v.Year, v.Transmission, v.Category, v.Note, v.ID)
	if err != nil {
		return mapUnique(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *vehicleRepo) SetVehicleStatus(ctx context.Context, id int64, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE vehicles SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *vehicleRepo) VehicleUsage(ctx context.Context, id int64, today string) (int, int, error) {
	var planned, students int
	err := r.db.QueryRowContext(ctx, `
SELECT (SELECT COUNT(*) FROM practice_lessons
         WHERE vehicle_id = @id AND status = 'planned' AND lesson_date >= @today),
       (SELECT COUNT(*) FROM students
         WHERE vehicle_id = @id AND status IN ('new', 'studying'))`,
		sql.Named("id", id), sql.Named("today", today)).Scan(&planned, &students)
	return planned, students, err
}

// ---------- Техобслуживание ----------

func (r *vehicleRepo) ListMaintenance(ctx context.Context, vehicleID int64) ([]model.MaintenanceRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT m.id, m.vehicle_id, m.kind, m.performed_at, m.next_due_at, m.mileage, m.note, m.employee_id,
       e.last_name, e.first_name, e.middle_name
FROM vehicle_maintenance m
LEFT JOIN employees e ON e.id = m.employee_id
WHERE m.vehicle_id = ?
ORDER BY m.performed_at DESC, m.id DESC`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.MaintenanceRow
	for rows.Next() {
		var m model.MaintenanceRow
		if err := rows.Scan(&m.ID, &m.VehicleID, &m.Kind, &m.PerformedAt, &m.NextDueAt, &m.Mileage, &m.Note,
			&m.EmployeeID, &m.PerformerLast, &m.PerformerFirst, &m.PerformerMiddle); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *vehicleRepo) AddMaintenance(ctx context.Context, m model.Maintenance) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO vehicle_maintenance (vehicle_id, kind, performed_at, next_due_at, mileage, note, employee_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.VehicleID, m.Kind, m.PerformedAt, m.NextDueAt, m.Mileage, m.Note, m.EmployeeID)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *vehicleRepo) DeleteMaintenance(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM vehicle_maintenance WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// ---------- Учебные площадки ----------

func (r *vehicleRepo) ListSites(ctx context.Context) ([]model.TrainingSite, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, address FROM training_sites ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.TrainingSite
	for rows.Next() {
		var s model.TrainingSite
		if err := rows.Scan(&s.ID, &s.Name, &s.Address); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *vehicleRepo) GetSite(ctx context.Context, id int64) (*model.TrainingSite, error) {
	var s model.TrainingSite
	err := r.db.QueryRowContext(ctx, `SELECT id, name, address FROM training_sites WHERE id = ?`, id).
		Scan(&s.ID, &s.Name, &s.Address)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *vehicleRepo) CreateSite(ctx context.Context, s model.TrainingSite) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO training_sites (name, address) VALUES (?, ?)`, s.Name, s.Address)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *vehicleRepo) UpdateSite(ctx context.Context, s model.TrainingSite) error {
	res, err := r.db.ExecContext(ctx, `UPDATE training_sites SET name = ?, address = ? WHERE id = ?`,
		s.Name, s.Address, s.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *vehicleRepo) DeleteSite(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM training_sites WHERE id = ?`, id)
	if err != nil {
		// на площадку ссылаются группы или занятия
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return apperror.ErrSiteInUse
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}
