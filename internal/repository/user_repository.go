package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

type NewAccount struct {
	Email        string
	PasswordHash string
	Role         string
}

type IUserRepo interface {
	FindByEmail(ctx context.Context, email string) (*model.UserWithName, error)
	FindByID(ctx context.Context, id int64) (*model.UserWithName, error)
	// CreateStudentUser создаёт карточку учащегося и учётную запись одной транзакцией.
	CreateStudentUser(ctx context.Context, email, passwordHash, firstName, lastName string) (int64, error)

	// Сотрудники («Учёт кадров»)
	ListEmployees(ctx context.Context, position, status string) ([]model.EmployeeRow, error)
	GetEmployee(ctx context.Context, id int64) (*model.EmployeeRow, error)
	CreateEmployee(ctx context.Context, e model.Employee, acc *NewAccount) (int64, error)
	UpdateEmployee(ctx context.Context, e model.Employee) error
	SetEmployeeAssignment(ctx context.Context, id int64, position, status string) error
	CreateEmployeeAccount(ctx context.Context, employeeID int64, acc NewAccount) error
	HasPlannedLessons(ctx context.Context, employeeID int64, today string) (bool, error)
	EmployeeStructure(ctx context.Context) ([]model.StructureRow, error)
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) IUserRepo {
	return &userRepo{db: db}
}

const userSelect = `
SELECT u.id, u.email, u.password_hash, u.role, u.status, u.student_id, u.employee_id, u.created_at,
       COALESCE(s.last_name,  e.last_name,  ''),
       COALESCE(s.first_name, e.first_name, ''),
       COALESCE(s.middle_name, e.middle_name)
FROM users u
LEFT JOIN students  s ON s.id = u.student_id
LEFT JOIN employees e ON e.id = u.employee_id
`

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.UserWithName, error) {
	return r.scanOne(r.db.QueryRowContext(ctx, userSelect+` WHERE u.email = ?`, email))
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*model.UserWithName, error) {
	return r.scanOne(r.db.QueryRowContext(ctx, userSelect+` WHERE u.id = ?`, id))
}

func (r *userRepo) scanOne(row *sql.Row) (*model.UserWithName, error) {
	var u model.UserWithName
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.Status, &u.StudentID, &u.EmployeeID, &u.CreatedAt,
		&u.LastName, &u.FirstName, &u.MiddleName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *userRepo) CreateStudentUser(ctx context.Context, email, passwordHash, firstName, lastName string) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() // если дойдём до Commit — это ничего не сделает

	res, err := tx.ExecContext(ctx,
		`INSERT INTO students (last_name, first_name, email, status) VALUES (?, ?, ?, 'new')`,
		lastName, firstName, email,
	)
	if err != nil {
		return 0, err
	}
	studentID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	res, err = tx.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, student_id) VALUES (?, ?, ?, ?)`,
		email, passwordHash, model.RoleStudent, studentID,
	)
	if err != nil {
		// email уникален: если такой уже есть, база сама откажет — это надёжнее предварительной проверки
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
			return 0, apperror.ErrEmailTaken
		}
		return 0, err
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return userID, nil
}

const employeeSelect = `
SELECT e.id, e.last_name, e.first_name, e.middle_name, e.position, e.status,
       e.phone, e.experience_years, e.classroom,
       u.id, u.email, u.status
FROM employees e
LEFT JOIN users u ON u.employee_id = e.id`

// и *sql.Row, и *sql.Rows умеют Scan — один сканер на оба случая
func scanEmployee(sc interface{ Scan(dest ...any) error }) (model.EmployeeRow, error) {
	var e model.EmployeeRow
	err := sc.Scan(
		&e.ID, &e.LastName, &e.FirstName, &e.MiddleName, &e.Position, &e.Status,
		&e.Phone, &e.ExperienceYears, &e.Classroom,
		&e.AccountID, &e.AccountEmail, &e.AccountStatus,
	)
	return e, err
}

func (r *userRepo) ListEmployees(ctx context.Context, position, status string) ([]model.EmployeeRow, error) {
	// Пустая строка = «не фильтровать по этому полю»
	rows, err := r.db.QueryContext(ctx, employeeSelect+`
WHERE (@pos = '' OR e.position = @pos) AND (@st = '' OR e.status = @st)
ORDER BY e.last_name, e.first_name`,
		sql.Named("pos", position), sql.Named("st", status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.EmployeeRow
	for rows.Next() {
		e, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *userRepo) GetEmployee(ctx context.Context, id int64) (*model.EmployeeRow, error) {
	e, err := scanEmployee(r.db.QueryRowContext(ctx, employeeSelect+` WHERE e.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// CreateEmployee: карточка сотрудника и (если передана) его учётная запись — одной транзакцией.
func (r *userRepo) CreateEmployee(ctx context.Context, e model.Employee, acc *NewAccount) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO employees (last_name, first_name, middle_name, position, phone, experience_years, classroom)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.LastName, e.FirstName, e.MiddleName, e.Position, e.Phone, e.ExperienceYears, e.Classroom)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if acc != nil {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO users (email, password_hash, role, employee_id) VALUES (?, ?, ?, ?)`,
			acc.Email, acc.PasswordHash, acc.Role, id); err != nil {
			return 0, mapUnique(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateEmployee меняет личные данные. Должность и статус — отдельным методом.
func (r *userRepo) UpdateEmployee(ctx context.Context, e model.Employee) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE employees SET last_name = ?, first_name = ?, middle_name = ?,
		        phone = ?, experience_years = ?, classroom = ?
		 WHERE id = ?`,
		e.LastName, e.FirstName, e.MiddleName, e.Phone, e.ExperienceYears, e.Classroom, e.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// SetEmployeeAssignment: должность и статус сотрудника + синхронно роль и блокировка его учётки.
func (r *userRepo) SetEmployeeAssignment(ctx context.Context, id int64, position, status string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE employees SET position = ?, status = ? WHERE id = ?`, position, status, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}

	// Уволен → учётка заблокирована; вернули в штат → разблокирована
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET role = ?, status = CASE WHEN ? = 'active' THEN 'active' ELSE 'blocked' END
		 WHERE employee_id = ?`, position, status, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *userRepo) CreateEmployeeAccount(ctx context.Context, employeeID int64, acc NewAccount) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, employee_id) VALUES (?, ?, ?, ?)`,
		acc.Email, acc.PasswordHash, acc.Role, employeeID)
	return mapUnique(err)
}

// HasPlannedLessons: есть ли у сотрудника занятия впереди (как преподавателя или как инструктора).
func (r *userRepo) HasPlannedLessons(ctx context.Context, employeeID int64, today string) (bool, error) {
	var has bool
	err := r.db.QueryRowContext(ctx, `
SELECT EXISTS(SELECT 1 FROM theory_lessons
              WHERE teacher_id = @id AND status = 'planned' AND lesson_date >= @today)
    OR EXISTS(SELECT 1 FROM practice_lessons
              WHERE instructor_id = @id AND status = 'planned' AND lesson_date >= @today)`,
		sql.Named("id", employeeID), sql.Named("today", today)).Scan(&has)
	return has, err
}

func (r *userRepo) EmployeeStructure(ctx context.Context) ([]model.StructureRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT position, SUM(status = 'active'), SUM(status = 'dismissed')
FROM employees GROUP BY position ORDER BY position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.StructureRow
	for rows.Next() {
		var s model.StructureRow
		if err := rows.Scan(&s.Position, &s.Active, &s.Dismissed); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
