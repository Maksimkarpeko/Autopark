package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"autoschool/internal/apperror"
	"autoschool/internal/model"
)

// IGradingRepo — запись посещаемости, результатов и экзаменов (то, чего не хватало,
// из-за чего экраны ученика показывали только данные seed).
type IGradingRepo interface {
	ListAttendance(ctx context.Context, kind string, lessonID int64) ([]model.AttendanceRow, error)
	SaveAttendance(ctx context.Context, kind string, lessonID int64, items []model.Attendance, markedBy *int64) error

	ListResults(ctx context.Context, studentID int64, kind, from, to string) ([]model.TrainingResultFull, error)
	GetResult(ctx context.Context, id int64) (*model.TrainingResultFull, error)
	CreateResult(ctx context.Context, r model.TrainingResult) (int64, error)
	UpdateResult(ctx context.Context, r model.TrainingResult) error
	DeleteResult(ctx context.Context, id int64) error

	ListExams(ctx context.Context, groupID int64, kind, status, from, to string) ([]model.ExamFull, error)
	GetExam(ctx context.Context, id int64) (*model.ExamFull, error)
	CreateExam(ctx context.Context, e model.Exam) (int64, error)
	UpdateExam(ctx context.Context, e model.Exam) error
	CancelExam(ctx context.Context, id int64) error

	ListExamResults(ctx context.Context, examID int64) ([]model.ExamResultRow, error)
	LastExamResult(ctx context.Context, examID, studentID int64) (*model.ExamResultRow, error)
	AddExamResult(ctx context.Context, r model.ExamResult) (int64, error)
	DeleteExamResult(ctx context.Context, id int64) error
}

type gradingRepo struct {
	db *sql.DB
}

func NewGradingRepo(db *sql.DB) IGradingRepo {
	return &gradingRepo{db: db}
}

const attendanceSelect = `
SELECT a.id, a.student_id, s.last_name, s.first_name, a.status, a.absence_reason,
       a.comment, a.marked_by, a.marked_at
FROM attendance a
JOIN students s ON s.id = a.student_id`

func (r *gradingRepo) ListAttendance(ctx context.Context, kind string, lessonID int64) ([]model.AttendanceRow, error) {
	col := "a.theory_lesson_id"
	if kind == "practice" {
		col = "a.practice_lesson_id"
	}
	rows, err := r.db.QueryContext(ctx, attendanceSelect+` WHERE `+col+` = ?
		ORDER BY s.last_name, s.first_name`, lessonID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.AttendanceRow
	for rows.Next() {
		var a model.AttendanceRow
		if err := rows.Scan(&a.ID, &a.StudentID, &a.StudentLast, &a.StudentFirst, &a.Status,
			&a.Reason, &a.Comment, &a.MarkedBy, &a.MarkedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *gradingRepo) SaveAttendance(ctx context.Context, kind string, lessonID int64, items []model.Attendance, markedBy *int64) error {
	col := "theory_lesson_id"
	if kind == "practice" {
		col = "practice_lesson_id"
	}
	// INSERT ... ON CONFLICT: повторная отметка обновляет существующую, а не дублируется.
	q := `INSERT INTO attendance (student_id, ` + col + `, status, absence_reason, comment, marked_by)
	      VALUES (?, ?, ?, ?, ?, ?)
	      ON CONFLICT(student_id, ` + col + `) DO UPDATE SET
	          status = excluded.status,
	          absence_reason = excluded.absence_reason,
	          comment = excluded.comment,
	          marked_by = excluded.marked_by,
	          marked_at = CURRENT_TIMESTAMP`

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, a := range items {
		reason, comment := a.Reason, a.Comment
		if _, err := tx.ExecContext(ctx, q, a.StudentID, lessonID, a.Status, reason, comment, markedBy); err != nil {
			return mapUnique(err)
		}
	}
	return tx.Commit()
}

const resultSelect = `
SELECT r.id, r.student_id, r.kind, r.theory_lesson_id, r.practice_lesson_id, r.result_date,
       r.title, r.subtitle, r.outcome, r.grade, r.comment, r.recorded_by, r.recorded_at,
       s.last_name || ' ' || s.first_name
FROM training_results r
JOIN students s ON s.id = r.student_id`

func scanResult(sc interface{ Scan(dest ...any) error }) (model.TrainingResultFull, error) {
	var r model.TrainingResultFull
	err := sc.Scan(
		&r.ID, &r.StudentID, &r.Kind, &r.TheoryLessonID, &r.PracticeLessonID, &r.Date,
		&r.Title, &r.Subtitle, &r.Outcome, &r.Grade, &r.Comment, &r.RecordedBy, &r.RecordedAt,
		&r.StudentName,
	)
	return r, err
}

func (r *gradingRepo) ListResults(ctx context.Context, studentID int64, kind, from, to string) ([]model.TrainingResultFull, error) {
	q := resultSelect + `
WHERE (@sid = 0 OR r.student_id = @sid) AND (@kind = '' OR r.kind = @kind)
  AND (@from = '' OR r.result_date >= @from) AND (@to = '' OR r.result_date <= @to)
ORDER BY r.result_date DESC, r.id DESC`
	rows, err := r.db.QueryContext(ctx, q,
		sql.Named("sid", studentID), sql.Named("kind", kind),
		sql.Named("from", from), sql.Named("to", to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.TrainingResultFull
	for rows.Next() {
		v, err := scanResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *gradingRepo) GetResult(ctx context.Context, id int64) (*model.TrainingResultFull, error) {
	v, err := scanResult(r.db.QueryRowContext(ctx, resultSelect+` WHERE r.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *gradingRepo) CreateResult(ctx context.Context, v model.TrainingResult) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
INSERT INTO training_results
    (student_id, kind, theory_lesson_id, practice_lesson_id, result_date, title, subtitle,
     outcome, grade, comment, recorded_by)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.StudentID, v.Kind, v.TheoryLessonID, v.PracticeLessonID, v.Date, v.Title, v.Subtitle,
		v.Outcome, v.Grade, v.Comment, v.RecordedBy)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *gradingRepo) UpdateResult(ctx context.Context, v model.TrainingResult) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE training_results SET student_id = ?, kind = ?, theory_lesson_id = ?, practice_lesson_id = ?,
       result_date = ?, title = ?, subtitle = ?, outcome = ?, grade = ?, comment = ?, recorded_by = ?
WHERE id = ?`,
		v.StudentID, v.Kind, v.TheoryLessonID, v.PracticeLessonID, v.Date, v.Title, v.Subtitle,
		v.Outcome, v.Grade, v.Comment, v.RecordedBy, v.ID)
	return affected(res, mapUnique(err))
}

func (r *gradingRepo) DeleteResult(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM training_results WHERE id = ?`, id)
	return affected(res, err)
}

const examSelect = `
SELECT e.id, e.group_id, e.kind, e.title, e.short_title, e.summary, e.description, e.stage, e.session,
       e.exam_date, e.start_time, e.location, e.location_note, e.questions_count, e.max_errors,
       e.arrival_minutes, e.commission_chair, e.notice, e.status,
       g.name,
       (SELECT COUNT(*) FROM students s WHERE s.group_id = e.group_id AND s.status <> 'expelled'),
       (SELECT COUNT(*) FROM exam_results er WHERE er.exam_id = e.id)
FROM exams e
JOIN groups g ON g.id = e.group_id`

func scanExam(sc interface{ Scan(dest ...any) error }) (model.ExamFull, error) {
	var e model.ExamFull
	err := sc.Scan(
		&e.ID, &e.GroupID, &e.Kind, &e.Title, &e.ShortTitle, &e.Summary, &e.Description, &e.Stage, &e.Session,
		&e.Date, &e.StartTime, &e.Location, &e.LocationNote, &e.QuestionsCount, &e.MaxErrors,
		&e.ArrivalMinutes, &e.CommissionChair, &e.Notice, &e.Status,
		&e.GroupName, &e.StudentsCount, &e.ResultsCount,
	)
	return e, err
}

func (r *gradingRepo) ListExams(ctx context.Context, groupID int64, kind, status, from, to string) ([]model.ExamFull, error) {
	rows, err := r.db.QueryContext(ctx, examSelect+`
WHERE (@gid = 0 OR e.group_id = @gid) AND (@kind = '' OR e.kind = @kind)
  AND (@st = '' OR e.status = @st)
  AND (@from = '' OR e.exam_date >= @from) AND (@to = '' OR e.exam_date <= @to)
ORDER BY e.exam_date, e.start_time, e.id`,
		sql.Named("gid", groupID), sql.Named("kind", kind), sql.Named("st", status),
		sql.Named("from", from), sql.Named("to", to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.ExamFull
	for rows.Next() {
		e, err := scanExam(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *gradingRepo) GetExam(ctx context.Context, id int64) (*model.ExamFull, error) {
	e, err := scanExam(r.db.QueryRowContext(ctx, examSelect+` WHERE e.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *gradingRepo) CreateExam(ctx context.Context, e model.Exam) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
INSERT INTO exams
    (group_id, kind, title, short_title, summary, description, stage, session, exam_date, start_time,
     location, location_note, questions_count, max_errors, arrival_minutes, commission_chair, notice, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.GroupID, e.Kind, e.Title, e.ShortTitle, e.Summary, e.Description, e.Stage, e.Session,
		e.Date, e.StartTime, e.Location, e.LocationNote, e.QuestionsCount, e.MaxErrors,
		e.ArrivalMinutes, e.CommissionChair, e.Notice, e.Status)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *gradingRepo) UpdateExam(ctx context.Context, e model.Exam) error {
	res, err := r.db.ExecContext(ctx, `
UPDATE exams SET group_id = ?, kind = ?, title = ?, short_title = ?, summary = ?, description = ?,
       stage = ?, session = ?, exam_date = ?, start_time = ?, location = ?, location_note = ?,
       questions_count = ?, max_errors = ?, arrival_minutes = ?, commission_chair = ?, notice = ?, status = ?
WHERE id = ?`,
		e.GroupID, e.Kind, e.Title, e.ShortTitle, e.Summary, e.Description, e.Stage, e.Session,
		e.Date, e.StartTime, e.Location, e.LocationNote, e.QuestionsCount, e.MaxErrors,
		e.ArrivalMinutes, e.CommissionChair, e.Notice, e.Status, e.ID)
	return affected(res, mapUnique(err))
}

func (r *gradingRepo) CancelExam(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `UPDATE exams SET status = 'cancelled' WHERE id = ?`, id)
	return affected(res, err)
}

const examResultSelect = `
SELECT r.id, r.exam_id, r.student_id, r.attempt_no, r.outcome, r.score, r.comment, r.recorded_by,
       s.last_name || ' ' || s.first_name, r.recorded_at
FROM exam_results r
JOIN students s ON s.id = r.student_id`

func scanExamResult(sc interface{ Scan(dest ...any) error }) (model.ExamResultRow, error) {
	var v model.ExamResultRow
	err := sc.Scan(&v.ID, &v.ExamID, &v.StudentID, &v.AttemptNo, &v.Outcome, &v.Score, &v.Comment,
		&v.RecordedBy, &v.StudentName, &v.RecordedAt)
	return v, err
}

func (r *gradingRepo) ListExamResults(ctx context.Context, examID int64) ([]model.ExamResultRow, error) {
	rows, err := r.db.QueryContext(ctx, examResultSelect+` WHERE r.exam_id = ?
		ORDER BY s.last_name, s.first_name, r.attempt_no`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.ExamResultRow
	for rows.Next() {
		v, err := scanExamResult(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *gradingRepo) LastExamResult(ctx context.Context, examID, studentID int64) (*model.ExamResultRow, error) {
	v, err := scanExamResult(r.db.QueryRowContext(ctx, examResultSelect+`
		WHERE r.exam_id = ? AND r.student_id = ? ORDER BY r.attempt_no DESC LIMIT 1`, examID, studentID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *gradingRepo) AddExamResult(ctx context.Context, v model.ExamResult) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
INSERT INTO exam_results (exam_id, student_id, attempt_no, outcome, score, comment, recorded_by)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ExamID, v.StudentID, v.AttemptNo, v.Outcome, v.Score, v.Comment, v.RecordedBy)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, apperror.Conflict("ATTEMPT_EXISTS", "Такая попытка уже записана")
		}
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *gradingRepo) DeleteExamResult(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM exam_results WHERE id = ?`, id)
	return affected(res, err)
}
