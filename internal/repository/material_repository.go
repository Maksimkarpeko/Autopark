package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

// MaterialUsageFilter — фильтры журнала списаний (0 / пустая строка — без фильтра).
type MaterialUsageFilter struct {
	From       string
	To         string
	MaterialID int64
	VehicleID  int64
	EmployeeID int64 // для инструктора — карточка его сотрудника
}

// IMaterialRepo — материалы, журнал расхода и агрегаты для отчётов.
type IMaterialRepo interface {
	ListMaterials(ctx context.Context) ([]model.MaterialRow, error)
	GetMaterial(ctx context.Context, id int64) (*model.MaterialRow, error)
	CreateMaterial(ctx context.Context, m model.Material) (int64, error)
	UpdateMaterial(ctx context.Context, m model.Material) error

	// CreateUsage в одной транзакции добавляет запись и уменьшает остаток.
	// Недостаток материала — apperror.Validation, откат транзакции.
	CreateUsage(ctx context.Context, u model.MaterialUsage) (int64, error)
	GetUsage(ctx context.Context, id int64) (*model.MaterialUsageRow, error)
	ListUsage(ctx context.Context, f MaterialUsageFilter) ([]model.MaterialUsageRow, error)

	Report(ctx context.Context, from, to string) ([]model.MaterialReportRow, error)
	VehicleUtilization(ctx context.Context, from, to string) ([]model.VehicleUtilizationRow, error)
}

type materialRepo struct {
	db *sql.DB
}

func NewMaterialRepo(db *sql.DB) IMaterialRepo {
	return &materialRepo{db: db}
}

// mapMaterialErr переводит понятные SQLite-ошибки в apperror.
func mapMaterialErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "UNIQUE constraint failed: materials.name"):
		return apperror.Conflict("MATERIAL_NAME_TAKEN", "Материал с таким названием уже существует")
	case strings.Contains(msg, "FOREIGN KEY constraint failed"):
		return apperror.ErrBadReference
	}
	return err
}

const materialSelect = `
SELECT m.id, m.name, m.unit, m.stock, m.min_stock, m.note,
       COALESCE((SELECT SUM(u.amount) FROM material_usage u WHERE u.material_id = m.id), 0.0)
FROM materials m`

func scanMaterial(sc interface{ Scan(dest ...any) error }) (model.MaterialRow, error) {
	var m model.MaterialRow
	err := sc.Scan(&m.ID, &m.Name, &m.Unit, &m.Stock, &m.MinStock, &m.Note, &m.UsedTotal)
	return m, err
}

func (r *materialRepo) ListMaterials(ctx context.Context) ([]model.MaterialRow, error) {
	rows, err := r.db.QueryContext(ctx, materialSelect+` ORDER BY m.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.MaterialRow
	for rows.Next() {
		m, err := scanMaterial(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *materialRepo) GetMaterial(ctx context.Context, id int64) (*model.MaterialRow, error) {
	m, err := scanMaterial(r.db.QueryRowContext(ctx, materialSelect+` WHERE m.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *materialRepo) CreateMaterial(ctx context.Context, m model.Material) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO materials (name, unit, stock, min_stock, note) VALUES (?, ?, ?, ?, ?)`,
		m.Name, m.Unit, m.Stock, m.MinStock, m.Note)
	if err != nil {
		return 0, mapMaterialErr(err)
	}
	return res.LastInsertId()
}

func (r *materialRepo) UpdateMaterial(ctx context.Context, m model.Material) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE materials SET name = ?, unit = ?, stock = ?, min_stock = ?, note = ? WHERE id = ?`,
		m.Name, m.Unit, m.Stock, m.MinStock, m.Note, m.ID)
	if err != nil {
		return mapMaterialErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// CreateUsage: вставка расхода и списание со склада — одна транзакция.
// Условие stock >= amount в UPDATE защищает от гонки между параллельными списаниями.
func (r *materialRepo) CreateUsage(ctx context.Context, u model.MaterialUsage) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // после Commit это ничего не сделает

	var stock float64
	err = tx.QueryRowContext(ctx, `SELECT stock FROM materials WHERE id = ?`, u.MaterialID).Scan(&stock)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, apperror.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if stock+1e-9 < u.Amount {
		return 0, apperror.Validation("Недостаточно материала на складе")
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE materials SET stock = stock - ? WHERE id = ? AND stock >= ?`,
		u.Amount, u.MaterialID, u.Amount)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, apperror.Validation("Недостаточно материала на складе")
	}

	res, err = tx.ExecContext(ctx,
		`INSERT INTO material_usage (material_id, vehicle_id, employee_id, amount, note, used_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		u.MaterialID, u.VehicleID, u.EmployeeID, u.Amount, u.Note, u.UsedAt)
	if err != nil {
		return 0, mapMaterialErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

const usageSelect = `
SELECT u.id, u.material_id, u.vehicle_id, u.employee_id, u.amount, u.note, u.used_at, u.created_at,
       m.name, v.plate, e.last_name, e.first_name, e.middle_name
FROM material_usage u
JOIN materials m ON m.id = u.material_id
LEFT JOIN vehicles v ON v.id = u.vehicle_id
LEFT JOIN employees e ON e.id = u.employee_id`

func scanUsage(sc interface{ Scan(dest ...any) error }) (model.MaterialUsageRow, error) {
	var u model.MaterialUsageRow
	err := sc.Scan(
		&u.ID, &u.MaterialID, &u.VehicleID, &u.EmployeeID, &u.Amount, &u.Note, &u.UsedAt, &u.CreatedAt,
		&u.MaterialName, &u.VehiclePlate, &u.EmployeeLast, &u.EmployeeFirst, &u.EmployeeMiddle,
	)
	return u, err
}

func (r *materialRepo) GetUsage(ctx context.Context, id int64) (*model.MaterialUsageRow, error) {
	u, err := scanUsage(r.db.QueryRowContext(ctx, usageSelect+` WHERE u.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *materialRepo) ListUsage(ctx context.Context, f MaterialUsageFilter) ([]model.MaterialUsageRow, error) {
	rows, err := r.db.QueryContext(ctx, usageSelect+`
WHERE (@from = '' OR u.used_at >= @from)
  AND (@to = '' OR u.used_at <= @to)
  AND (@mid = 0 OR u.material_id = @mid)
  AND (@vid = 0 OR u.vehicle_id = @vid)
  AND (@eid = 0 OR u.employee_id = @eid)
ORDER BY u.used_at DESC, u.id DESC`,
		sql.Named("from", f.From), sql.Named("to", f.To),
		sql.Named("mid", f.MaterialID), sql.Named("vid", f.VehicleID), sql.Named("eid", f.EmployeeID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.MaterialUsageRow
	for rows.Next() {
		u, err := scanUsage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// Report: остаток m.stock — это endingBalance; openingBalance = endingBalance + расход за период.
func (r *materialRepo) Report(ctx context.Context, from, to string) ([]model.MaterialReportRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT m.id, m.name, m.unit, m.stock, m.min_stock,
       COALESCE(SUM(u.amount), 0.0)
FROM materials m
LEFT JOIN material_usage u ON u.material_id = m.id
    AND (@from = '' OR u.used_at >= @from)
    AND (@to = '' OR u.used_at <= @to)
GROUP BY m.id
ORDER BY m.name`,
		sql.Named("from", from), sql.Named("to", to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.MaterialReportRow
	for rows.Next() {
		var row model.MaterialReportRow
		if err := rows.Scan(&row.MaterialID, &row.Name, &row.Unit, &row.Stock, &row.MinStock, &row.Used); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// VehicleUtilization: загрузка автомобилей по практическим занятиям (без новой таблицы).
// doneHours учитывает только занятия со статусом done и отметкой present.
func (r *materialRepo) VehicleUtilization(ctx context.Context, from, to string) ([]model.VehicleUtilizationRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT v.id, v.plate, v.brand, v.model, v.status,
       e.last_name, e.first_name, e.middle_name,
       COALESCE(st.lessons_count, 0),
       COALESCE(st.planned_hours, 0.0),
       COALESCE(st.done_hours, 0.0)
FROM vehicles v
LEFT JOIN employees e ON e.id = v.employee_id
LEFT JOIN (
    SELECT pl.vehicle_id,
           COUNT(*) AS lessons_count,
           CAST(SUM(pl.hours) AS REAL) AS planned_hours,
           CAST(SUM(CASE WHEN pl.status = 'done' AND a.status = 'present' THEN pl.hours ELSE 0 END) AS REAL) AS done_hours
    FROM practice_lessons pl
    LEFT JOIN attendance a ON a.practice_lesson_id = pl.id
    WHERE pl.status <> 'cancelled'
      AND (@from = '' OR pl.lesson_date >= @from)
      AND (@to = '' OR pl.lesson_date <= @to)
    GROUP BY pl.vehicle_id
) st ON st.vehicle_id = v.id
ORDER BY v.plate`,
		sql.Named("from", from), sql.Named("to", to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.VehicleUtilizationRow
	for rows.Next() {
		var row model.VehicleUtilizationRow
		if err := rows.Scan(
			&row.VehicleID, &row.Plate, &row.Brand, &row.Model, &row.Status,
			&row.InstructorLast, &row.InstructorFirst, &row.InstructorMiddle,
			&row.LessonsCount, &row.PlannedHours, &row.DoneHours,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
