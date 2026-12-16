package repository

import (
	"context"
	"database/sql"
	"errors"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

type IStudentRepo interface {
	// GetProfileRow находит учащегося по id пользователя и собирает данные профиля одним запросом.
	GetProfileRow(ctx context.Context, userID int64) (*model.StudentProfileRow, error)
	ListDocuments(ctx context.Context, studentID int64) ([]model.Document, error)
	GetStudentID(ctx context.Context, userID int64) (int64, error)
	UpdateContacts(ctx context.Context, userID int64, phone, email, address *string) error
	GetHoursStats(ctx context.Context, studentID int64) (*model.HoursStats, error)
	IsAdmissionConfirmed(ctx context.Context, studentID int64) (bool, error)
	ListStudents(ctx context.Context, f StudentFilter) ([]model.StudentRow, error)
	GetStudent(ctx context.Context, id int64) (*model.StudentRow, error)
	CreateStudent(ctx context.Context, s model.Student, acc *NewAccount) (int64, error)
	UpdateStudent(ctx context.Context, s model.Student) error
	SetEnrollment(ctx context.Context, id int64, e model.Enrollment) error
	CreateStudentAccount(ctx context.Context, studentID int64, acc NewAccount) error

	GetDocument(ctx context.Context, id int64) (*model.Document, error)
	CreateDocument(ctx context.Context, d model.Document) (int64, error)
	UpdateDocument(ctx context.Context, d model.Document) error
	DeleteDocument(ctx context.Context, id int64) error

	ListContracts(ctx context.Context, studentID int64) ([]model.Contract, error)
	GetContract(ctx context.Context, id int64) (*model.Contract, error)
	CreateContract(ctx context.Context, c model.Contract) (int64, error)
	UpdateContract(ctx context.Context, c model.Contract) error
}

type StudentFilter struct {
	GroupID int64  // 0 — все группы
	Status  string // "" — все статусы
}

type studentRepo struct {
	db *sql.DB
}

func NewStudentRepo(db *sql.DB) IStudentRepo {
	return &studentRepo{db: db}
}

const profileQuery = `
SELECT
  s.id, s.last_name, s.first_name, s.middle_name, s.birth_date, s.phone, s.email, s.address, s.status,
  g.name, g.branch, g.category, g.study_form, g.planned_end_date, g.theory_hours_total, g.driving_hours_total,
  t.last_name, t.first_name, t.middle_name, t.classroom,
  i.last_name, i.first_name, i.middle_name, i.experience_years,
  v.brand, v.model, v.plate, v.transmission, v.note,
  ts.name, ts.address,
  c.number, c.signed_at, c.archive_number, c.pdn_consent_received
FROM users u
JOIN students s            ON s.id  = u.student_id
LEFT JOIN groups g         ON g.id  = s.group_id
LEFT JOIN employees t      ON t.id  = g.teacher_id
LEFT JOIN employees i      ON i.id  = s.instructor_id
LEFT JOIN vehicles v       ON v.id  = s.vehicle_id
LEFT JOIN training_sites ts ON ts.id = g.site_id
LEFT JOIN contracts c      ON c.id  = (
    SELECT id FROM contracts WHERE student_id = s.id ORDER BY signed_at DESC, id DESC LIMIT 1
)
WHERE u.id = ?`

func (r *studentRepo) GetProfileRow(ctx context.Context, userID int64) (*model.StudentProfileRow, error) {
	var p model.StudentProfileRow
	err := r.db.QueryRowContext(ctx, profileQuery, userID).Scan(
		&p.StudentID, &p.LastName, &p.FirstName, &p.MiddleName, &p.BirthDate, &p.Phone, &p.Email, &p.Address, &p.Status,
		&p.GroupName, &p.Branch, &p.Category, &p.StudyForm, &p.PlannedEnd, &p.TheoryTotal, &p.DrivingTotal,
		&p.TeacherLast, &p.TeacherFirst, &p.TeacherMiddle, &p.TeacherRoom,
		&p.InstrLast, &p.InstrFirst, &p.InstrMiddle, &p.InstrExperience,
		&p.VehicleBrand, &p.VehicleModel, &p.VehiclePlate, &p.VehicleTransmission, &p.VehicleNote,
		&p.SiteName, &p.SiteAddress,
		&p.ContractNumber, &p.ContractSignedAt, &p.ArchiveNumber, &p.PDNConsent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		// у пользователя нет карточки учащегося (например, это админ)
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *studentRepo) ListDocuments(ctx context.Context, studentID int64) ([]model.Document, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, student_id, doc_type, number, issued_at, issued_by, valid_until
		 FROM student_documents WHERE student_id = ? ORDER BY id`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []model.Document
	for rows.Next() {
		var d model.Document
		if err := rows.Scan(&d.ID, &d.StudentID, &d.DocType, &d.Number, &d.IssuedAt, &d.IssuedBy, &d.ValidUntil); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

// GetStudentID по id пользователя находит id его карточки учащегося.
func (r *studentRepo) GetStudentID(ctx context.Context, userID int64) (int64, error) {
	var id sql.NullInt64
	err := r.db.QueryRowContext(ctx, `SELECT student_id FROM users WHERE id = ?`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !id.Valid) {
		return 0, apperror.ErrNotFound // пользователь не связан с учащимся (например, админ)
	}
	if err != nil {
		return 0, err
	}
	return id.Int64, nil
}

// UpdateContacts меняет только три разрешённых поля. Остальные колонки не затрагиваются.
func (r *studentRepo) UpdateContacts(ctx context.Context, userID int64, phone, email, address *string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE students SET phone = ?, email = ?, address = ?
		 WHERE id = (SELECT student_id FROM users WHERE id = ?)`,
		phone, email, address, userID,
	)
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
func (r *studentRepo) GetHoursStats(ctx context.Context, studentID int64) (*model.HoursStats, error) {
	var st model.HoursStats

	// Один запрос, много «скалярных» подзапросов — каждый возвращает ровно одно число.
	// @sid — именованный параметр: один раз передали, используем сколько угодно раз.
	err := r.db.QueryRowContext(ctx, `
SELECT
  (SELECT COUNT(*) FROM theory_lessons
     WHERE status = 'done' AND group_id = (SELECT group_id FROM students WHERE id = @sid)),
  (SELECT COUNT(*) FROM practice_lessons
     WHERE status = 'done' AND student_id = @sid),
  (SELECT COALESCE(SUM(tl.hours), 0) FROM attendance a
     JOIN theory_lessons tl ON tl.id = a.theory_lesson_id
     WHERE a.student_id = @sid AND a.status = 'present' AND tl.status = 'done'),
  (SELECT COALESCE(SUM(pl.hours), 0) FROM attendance a
     JOIN practice_lessons pl ON pl.id = a.practice_lesson_id
     WHERE a.student_id = @sid AND a.status = 'present' AND pl.status = 'done'),
  COALESCE((SELECT g.theory_hours_total FROM students s
     JOIN groups g ON g.id = s.group_id WHERE s.id = @sid), 0),
  COALESCE((SELECT g.driving_hours_total FROM students s
     JOIN groups g ON g.id = s.group_id WHERE s.id = @sid), 0),
  (SELECT COUNT(*) FROM attendance WHERE student_id = @sid AND status = 'present'),
  (SELECT COUNT(*) FROM attendance WHERE student_id = @sid AND status IN ('absent','absent_excused'))
`, sql.Named("sid", studentID)).Scan(
		&st.DoneTheory, &st.DonePractice, &st.TheoryHours, &st.DrivingHours,
		&st.TheoryTotal, &st.DrivingTotal, &st.Attended, &st.Missed,
	)
	if err != nil {
		return nil, err
	}

	// Последний пропуск — чтобы показать причину («Уважительная причина (справка)»)
	var status string
	var reason sql.NullString
	err = r.db.QueryRowContext(ctx, `
SELECT status, absence_reason FROM attendance
WHERE student_id = @sid AND status IN ('absent','absent_excused')
ORDER BY marked_at DESC, id DESC LIMIT 1`, sql.Named("sid", studentID)).Scan(&status, &reason)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		// пропусков нет — LastMiss остаётся nil
	case err != nil:
		return nil, err
	default:
		miss := &model.MissInfo{Excused: status == "absent_excused"}
		if reason.Valid {
			miss.Reason = &reason.String
		}
		st.LastMiss = miss
	}
	return &st, nil
}

func (r *studentRepo) IsAdmissionConfirmed(ctx context.Context, studentID int64) (bool, error) {
	var ok bool
	err := r.db.QueryRowContext(ctx,
		`SELECT admission_confirmed FROM students WHERE id = ?`, studentID).Scan(&ok)
	if errors.Is(err, sql.ErrNoRows) {
		return false, apperror.ErrNotFound
	}
	return ok, err
}

const studentSelect = `
SELECT s.id, s.group_id, s.instructor_id, s.vehicle_id, s.last_name, s.first_name, s.middle_name,
       s.birth_date, s.phone, s.email, s.address, s.status, s.registered_at, s.admission_confirmed,
       g.name, i.last_name, i.first_name, i.middle_name, v.brand, v.model, v.plate,
       (SELECT number FROM contracts WHERE student_id = s.id ORDER BY signed_at DESC, id DESC LIMIT 1),
       u.email, u.status
FROM students s
LEFT JOIN groups    g ON g.id = s.group_id
LEFT JOIN employees i ON i.id = s.instructor_id
LEFT JOIN vehicles  v ON v.id = s.vehicle_id
LEFT JOIN users     u ON u.student_id = s.id`

func scanStudent(sc interface{ Scan(dest ...any) error }) (model.StudentRow, error) {
	var s model.StudentRow
	err := sc.Scan(
		&s.ID, &s.GroupID, &s.InstructorID, &s.VehicleID, &s.LastName, &s.FirstName, &s.MiddleName,
		&s.BirthDate, &s.Phone, &s.Email, &s.Address, &s.Status, &s.RegisteredAt, &s.AdmissionConfirmed,
		&s.GroupName, &s.InstructorLast, &s.InstructorFirst, &s.InstructorMiddle,
		&s.VehicleBrand, &s.VehicleModel, &s.VehiclePlate,
		&s.ContractNumber, &s.AccountEmail, &s.AccountStatus,
	)
	return s, err
}

func (r *studentRepo) ListStudents(ctx context.Context, f StudentFilter) ([]model.StudentRow, error) {
	rows, err := r.db.QueryContext(ctx, studentSelect+`
WHERE (@gid = 0 OR s.group_id = @gid) AND (@st = '' OR s.status = @st)
ORDER BY s.last_name, s.first_name`,
		sql.Named("gid", f.GroupID), sql.Named("st", f.Status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.StudentRow
	for rows.Next() {
		s, err := scanStudent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *studentRepo) GetStudent(ctx context.Context, id int64) (*model.StudentRow, error) {
	s, err := scanStudent(r.db.QueryRowContext(ctx, studentSelect+` WHERE s.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateStudent: карточка учащегося и (если передана) его учётная запись — одной транзакцией.
func (r *studentRepo) CreateStudent(ctx context.Context, s model.Student, acc *NewAccount) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO students (group_id, last_name, first_name, middle_name, birth_date, phone, email, address, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.GroupID, s.LastName, s.FirstName, s.MiddleName, s.BirthDate, s.Phone, s.Email, s.Address, s.Status)
	if err != nil {
		return 0, mapUnique(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if acc != nil {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO users (email, password_hash, role, student_id) VALUES (?, ?, ?, ?)`,
			acc.Email, acc.PasswordHash, acc.Role, id); err != nil {
			return 0, mapUnique(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateStudent меняет личные данные. Группа, статус и допуск — через SetEnrollment.
func (r *studentRepo) UpdateStudent(ctx context.Context, s model.Student) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE students SET last_name = ?, first_name = ?, middle_name = ?, birth_date = ?,
		        phone = ?, email = ?, address = ?
		 WHERE id = ?`,
		s.LastName, s.FirstName, s.MiddleName, s.BirthDate, s.Phone, s.Email, s.Address, s.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// SetEnrollment: зачисление (группа, инструктор, автомобиль, статус, допуск).
// Отчисление блокирует учётную запись и отменяет будущие занятия вождения.
func (r *studentRepo) SetEnrollment(ctx context.Context, id int64, e model.Enrollment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE students SET group_id = ?, instructor_id = ?, vehicle_id = ?, status = ?, admission_confirmed = ?
		 WHERE id = ?`,
		e.GroupID, e.InstructorID, e.VehicleID, e.Status, e.AdmissionConfirmed, id)
	if err != nil {
		return mapUnique(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET status = CASE WHEN ? = 'expelled' THEN 'blocked' ELSE 'active' END
		 WHERE student_id = ?`, e.Status, id); err != nil {
		return err
	}
	if e.Status == model.StatusExpelled {
		if _, err := tx.ExecContext(ctx,
			`UPDATE practice_lessons SET status = 'cancelled' WHERE student_id = ? AND status = 'planned'`,
			id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *studentRepo) CreateStudentAccount(ctx context.Context, studentID int64, acc NewAccount) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, student_id) VALUES (?, ?, ?, ?)`,
		acc.Email, acc.PasswordHash, acc.Role, studentID)
	return mapUnique(err)
}

func (r *studentRepo) GetDocument(ctx context.Context, id int64) (*model.Document, error) {
	var d model.Document
	err := r.db.QueryRowContext(ctx,
		`SELECT id, student_id, doc_type, number, issued_at, issued_by, valid_until
		 FROM student_documents WHERE id = ?`, id).
		Scan(&d.ID, &d.StudentID, &d.DocType, &d.Number, &d.IssuedAt, &d.IssuedBy, &d.ValidUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *studentRepo) CreateDocument(ctx context.Context, d model.Document) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO student_documents (student_id, doc_type, number, issued_at, issued_by, valid_until)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		d.StudentID, d.DocType, d.Number, d.IssuedAt, d.IssuedBy, d.ValidUntil)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *studentRepo) UpdateDocument(ctx context.Context, d model.Document) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE student_documents SET doc_type = ?, number = ?, issued_at = ?, issued_by = ?, valid_until = ?
		 WHERE id = ?`,
		d.DocType, d.Number, d.IssuedAt, d.IssuedBy, d.ValidUntil, d.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *studentRepo) DeleteDocument(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM student_documents WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

const contractCols = `id, student_id, number, signed_at, price, status, note, archive_number, pdn_consent_received`

func scanContract(sc interface{ Scan(dest ...any) error }) (model.Contract, error) {
	var c model.Contract
	err := sc.Scan(&c.ID, &c.StudentID, &c.Number, &c.SignedAt, &c.Price, &c.Status,
		&c.Note, &c.ArchiveNumber, &c.PDNConsentReceived)
	return c, err
}

func (r *studentRepo) ListContracts(ctx context.Context, studentID int64) ([]model.Contract, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+contractCols+` FROM contracts WHERE student_id = ? ORDER BY signed_at DESC, id DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Contract
	for rows.Next() {
		c, err := scanContract(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *studentRepo) GetContract(ctx context.Context, id int64) (*model.Contract, error) {
	c, err := scanContract(r.db.QueryRowContext(ctx, `SELECT `+contractCols+` FROM contracts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *studentRepo) CreateContract(ctx context.Context, c model.Contract) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO contracts (student_id, number, signed_at, price, status, note, archive_number, pdn_consent_received)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.StudentID, c.Number, c.SignedAt, c.Price, c.Status, c.Note, c.ArchiveNumber, c.PDNConsentReceived)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *studentRepo) UpdateContract(ctx context.Context, c model.Contract) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE contracts SET number = ?, signed_at = ?, price = ?, status = ?, note = ?,
		        archive_number = ?, pdn_consent_received = ?
		 WHERE id = ?`,
		c.Number, c.SignedAt, c.Price, c.Status, c.Note, c.ArchiveNumber, c.PDNConsentReceived, c.ID)
	if err != nil {
		return mapUnique(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}
