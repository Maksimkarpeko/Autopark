package repository

import (
	"autoschool/internal/apperror"
	"autoschool/internal/model"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type StaffLessonFilter struct {
	Kind      string // "" — оба вида
	ID        int64  // 0 — любое
	From, To  string // период по датам, включительно
	GroupID   int64
	PersonID  int64 // преподаватель (теория) или инструктор (практика)
	StudentID int64
	Status    string
}

// ConflictQuery: что проверяем на занятость. Нулевое значение поля = «это не проверять».
type ConflictQuery struct {
	Date, Start, End string
	ExcludeKind      string // самого переносимого занятия не считаем помехой
	ExcludeID        int64
	TeacherID        int64
	GroupID          int64
	StudentID        int64
	InstructorID     int64
	VehicleID        int64
	Location         string
}

// LessonFilter — что именно выбрать. Пустое поле = «не фильтровать».
type LessonFilter struct {
	Kind   string // "theory" | "practice"
	ID     int64  // конкретное занятие (для «Подробнее»)
	When   string // "upcoming" | "past" (нужен Now)
	Status string // "planned" | "done" | "cancelled"
	Now    string // "2006-01-02 15:04"
	Limit  int
}
type GroupFilter struct {
	Status    string // "" — все
	TeacherID int64  // 0 — все преподаватели
}

type ITrainingRepo interface {
	FindLessons(ctx context.Context, studentID int64, f LessonFilter) ([]model.LessonRow, error)
	ListExams(ctx context.Context, studentID int64) ([]model.ExamRow, error)
	ListTrainingResults(ctx context.Context, studentID int64) ([]model.TrainingResultRow, error)

	ListGroups(ctx context.Context, f GroupFilter) ([]model.GroupRow, error)
	GetGroup(ctx context.Context, id int64) (*model.GroupRow, error)
	CreateGroup(ctx context.Context, g model.Group) (int64, error)
	UpdateGroup(ctx context.Context, g model.Group) error
	DeleteGroup(ctx context.Context, id int64) error

	ListStaffLessons(ctx context.Context, f StaffLessonFilter) ([]model.StaffLessonRow, error)
	CreateTheoryLesson(ctx context.Context, l model.TheoryLesson) (int64, error)
	CreatePracticeLesson(ctx context.Context, l model.PracticeLesson) (int64, error)
	UpdateTheoryLesson(ctx context.Context, l model.TheoryLesson) error
	UpdatePracticeLesson(ctx context.Context, l model.PracticeLesson) error
	RescheduleLesson(ctx context.Context, kind string, id int64, date, start, end string, hours int) error
	SetLessonStatus(ctx context.Context, kind string, id int64, status string) error
	FindConflicts(ctx context.Context, q ConflictQuery) ([]model.Conflict, error)
	WeeklyHoursNorm(ctx context.Context, employeeID int64) (int, error)
}

type trainingRepo struct {
	db *sql.DB
}

func NewTrainingRepo(db *sql.DB) ITrainingRepo {
	return &trainingRepo{db: db}
}

// Теория (занятия группы ученика) и практика (занятия самого ученика) лежат в разных
// таблицах. UNION ALL склеивает их в один список с одинаковыми колонками.
const lessonsBase = `
SELECT kind, id, lesson_date, start_time, end_time, hours, topic, description, status, attendance,
       person_last, person_first, person_middle,
       vehicle_brand, vehicle_model, vehicle_plate,
       place_name, place_address
FROM (
  SELECT 'theory' AS kind, tl.id AS id, tl.lesson_date AS lesson_date, tl.start_time AS start_time,
         tl.end_time AS end_time, tl.hours AS hours, tl.topic AS topic, tl.description AS description,
         tl.status AS status, a.status AS attendance,
         e.last_name AS person_last, e.first_name AS person_first, e.middle_name AS person_middle,
         NULL AS vehicle_brand, NULL AS vehicle_model, NULL AS vehicle_plate,
         tl.location AS place_name, tl.address AS place_address
  FROM theory_lessons tl
  LEFT JOIN employees  e ON e.id = tl.teacher_id
  LEFT JOIN attendance a ON a.theory_lesson_id = tl.id AND a.student_id = @sid
  WHERE tl.group_id = (SELECT group_id FROM students WHERE id = @sid)

  UNION ALL

  SELECT 'practice', pl.id, pl.lesson_date, pl.start_time, pl.end_time, pl.hours, pl.topic, pl.description,
         pl.status, a.status,
         e.last_name, e.first_name, e.middle_name,
         v.brand, v.model, v.plate,
         COALESCE(ts.name || COALESCE(', ' || pl.spot, ''), pl.spot), ts.address
  FROM practice_lessons pl
  LEFT JOIN employees      e  ON e.id  = pl.instructor_id
  LEFT JOIN vehicles       v  ON v.id  = pl.vehicle_id
  LEFT JOIN training_sites ts ON ts.id = pl.site_id
  LEFT JOIN attendance     a  ON a.practice_lesson_id = pl.id AND a.student_id = pl.student_id
  WHERE pl.student_id = @sid
)
WHERE 1 = 1`

func (r *trainingRepo) FindLessons(ctx context.Context, studentID int64, f LessonFilter) ([]model.LessonRow, error) {
	q := lessonsBase
	args := []any{sql.Named("sid", studentID)}

	// Условия добавляем кусками. Значения от пользователя в текст SQL НЕ попадают:
	// они идут только параметрами (@kind, @id, @now), поэтому SQL-инъекция невозможна.
	if f.Kind != "" {
		q += ` AND kind = @kind`
		args = append(args, sql.Named("kind", f.Kind))
	}
	if f.ID != 0 {
		q += ` AND id = @id`
		args = append(args, sql.Named("id", f.ID))
	}
	if f.Status != "" {
		q += ` AND status = @status`
		args = append(args, sql.Named("status", f.Status))
	}

	order := ` ORDER BY lesson_date DESC, start_time DESC` // архив: сначала свежие
	switch f.When {
	case "upcoming":
		q += ` AND (lesson_date || ' ' || start_time) >= @now`
		args = append(args, sql.Named("now", f.Now))
		order = ` ORDER BY lesson_date, start_time` // будущие: сначала ближайшие
	case "past":
		q += ` AND (lesson_date || ' ' || start_time) < @now`
		args = append(args, sql.Named("now", f.Now))
	}
	q += order

	if f.Limit > 0 {
		q += fmt.Sprintf(` LIMIT %d`, f.Limit) // число из нашего кода, не от пользователя
	}

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.LessonRow
	for rows.Next() {
		var l model.LessonRow
		if err := rows.Scan(
			&l.Kind, &l.ID, &l.Date, &l.StartTime, &l.EndTime, &l.Hours, &l.Topic, &l.Description,
			&l.Status, &l.Attendance,
			&l.PersonLast, &l.PersonFirst, &l.PersonMiddle,
			&l.VehicleBrand, &l.VehicleModel, &l.VehiclePlate,
			&l.PlaceName, &l.PlaceAddress,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Экзамены группы ученика + его ПОСЛЕДНЯЯ попытка по каждому (подзапрос MAX(attempt_no)).
func (r *trainingRepo) ListExams(ctx context.Context, studentID int64) ([]model.ExamRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT e.id, e.kind, e.title, e.short_title, e.summary, e.description, e.stage, e.session,
       e.exam_date, e.start_time, e.location, e.location_note, e.questions_count, e.max_errors,
       e.arrival_minutes, e.commission_chair, e.notice, e.status,
       r.attempt_no, r.outcome, r.score, r.comment, r.recorded_at
FROM exams e
LEFT JOIN exam_results r
       ON r.exam_id = e.id AND r.student_id = @sid
      AND r.attempt_no = (SELECT MAX(attempt_no) FROM exam_results
                          WHERE exam_id = e.id AND student_id = @sid)
WHERE e.group_id = (SELECT group_id FROM students WHERE id = @sid)
ORDER BY e.exam_date, e.start_time`, sql.Named("sid", studentID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.ExamRow
	for rows.Next() {
		var e model.ExamRow
		if err := rows.Scan(
			&e.ID, &e.Kind, &e.Title, &e.ShortTitle, &e.Summary, &e.Description, &e.Stage, &e.Session,
			&e.Date, &e.StartTime, &e.Location, &e.LocationNote, &e.QuestionsCount, &e.MaxErrors,
			&e.ArrivalMinutes, &e.CommissionChair, &e.Notice, &e.Status,
			&e.Attempt, &e.Outcome, &e.Score, &e.ResultComment, &e.RecordedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *trainingRepo) ListTrainingResults(ctx context.Context, studentID int64) ([]model.TrainingResultRow, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT kind, result_date, title, subtitle, outcome, grade, comment, recorded_at
FROM training_results
WHERE student_id = ?
ORDER BY result_date DESC, id DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.TrainingResultRow
	for rows.Next() {
		var t model.TrainingResultRow
		if err := rows.Scan(&t.Kind, &t.Date, &t.Title, &t.Subtitle, &t.Outcome,
			&t.Grade, &t.Comment, &t.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

const groupSelect = `
SELECT g.id, g.name, g.branch, g.category, g.study_form, g.status, g.start_date, g.planned_end_date,
       g.theory_hours_total, g.driving_hours_total, g.teacher_id, g.site_id,
       t.last_name, t.first_name, t.middle_name, ts.name,
       (SELECT COUNT(*) FROM students s WHERE s.group_id = g.id AND s.status <> 'expelled'),
       (SELECT COALESCE(SUM(hours), 0) FROM theory_lessons WHERE group_id = g.id AND status = 'done'),
       (SELECT ROUND(100.0 * SUM(a.status = 'present') / COUNT(*), 1)
          FROM attendance a JOIN theory_lessons tl ON tl.id = a.theory_lesson_id
         WHERE tl.group_id = g.id AND tl.status = 'done')
FROM groups g
LEFT JOIN employees t       ON t.id  = g.teacher_id
LEFT JOIN training_sites ts ON ts.id = g.site_id`

func scanGroup(sc interface{ Scan(dest ...any) error }) (model.GroupRow, error) {
	var g model.GroupRow
	err := sc.Scan(
		&g.ID, &g.Name, &g.Branch, &g.Category, &g.StudyForm, &g.Status, &g.StartDate, &g.PlannedEndDate,
		&g.TheoryHoursTotal, &g.DrivingHoursTotal, &g.TeacherID, &g.SiteID,
		&g.TeacherLast, &g.TeacherFirst, &g.TeacherMiddle, &g.SiteName,
		&g.StudentsCount, &g.TheoryHoursDone, &g.AvgAttendance,
	)
	return g, err
}

func (r *trainingRepo) ListGroups(ctx context.Context, f GroupFilter) ([]model.GroupRow, error) {
	rows, err := r.db.QueryContext(ctx, groupSelect+`
WHERE (@st = '' OR g.status = @st) AND (@tid = 0 OR g.teacher_id = @tid)
ORDER BY g.start_date DESC, g.name`,
		sql.Named("st", f.Status), sql.Named("tid", f.TeacherID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.GroupRow
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *trainingRepo) GetGroup(ctx context.Context, id int64) (*model.GroupRow, error) {
	g, err := scanGroup(r.db.QueryRowContext(ctx, groupSelect+` WHERE g.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *trainingRepo) CreateGroup(ctx context.Context, g model.Group) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO groups (name, branch, category, study_form, status, start_date, planned_end_date,
		                     theory_hours_total, driving_hours_total, teacher_id, site_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Name, g.Branch, g.Category, g.StudyForm, g.Status, g.StartDate, g.PlannedEndDate,
		g.TheoryHoursTotal, g.DrivingHoursTotal, g.TeacherID, g.SiteID)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *trainingRepo) UpdateGroup(ctx context.Context, g model.Group) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE groups SET name = ?, branch = ?, category = ?, study_form = ?, status = ?, start_date = ?,
		        planned_end_date = ?, theory_hours_total = ?, driving_hours_total = ?, teacher_id = ?, site_id = ?
		 WHERE id = ?`,
		g.Name, g.Branch, g.Category, g.StudyForm, g.Status, g.StartDate, g.PlannedEndDate,
		g.TheoryHoursTotal, g.DrivingHoursTotal, g.TeacherID, g.SiteID, g.ID)
	if err != nil {
		return mapUnique(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *trainingRepo) DeleteGroup(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM groups WHERE id = ?`, id)
	if err != nil {
		// на группу ссылаются учащиеся, занятия или экзамены
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return apperror.ErrGroupInUse
		}
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// теория и практика лежат в разных таблицах; UNION ALL приводит их к одному виду
const staffLessonsSQL = `
SELECT kind, id, lesson_date, start_time, end_time, hours, topic, description, status, location, address, format,
       group_id, group_name, group_category, students_count,
       person_id, person_last, person_first, person_middle,
       student_id, student_last, student_first, student_middle,
       vehicle_id, vehicle_brand, vehicle_model, vehicle_plate, site_id, site_name,
       present, absent, excused
FROM (
  SELECT 'theory' AS kind, tl.id AS id, tl.lesson_date AS lesson_date, tl.start_time AS start_time,
         tl.end_time AS end_time, tl.hours AS hours, tl.topic AS topic, tl.description AS description,
         tl.status AS status, tl.location AS location, tl.address AS address, tl.format AS format,
         g.id AS group_id, g.name AS group_name, g.category AS group_category,
         (SELECT COUNT(*) FROM students s WHERE s.group_id = g.id AND s.status <> 'expelled') AS students_count,
         e.id AS person_id, e.last_name AS person_last, e.first_name AS person_first, e.middle_name AS person_middle,
         NULL AS student_id, NULL AS student_last, NULL AS student_first, NULL AS student_middle,
         NULL AS vehicle_id, NULL AS vehicle_brand, NULL AS vehicle_model, NULL AS vehicle_plate,
         NULL AS site_id, NULL AS site_name,
         (SELECT COUNT(*) FROM attendance a WHERE a.theory_lesson_id = tl.id AND a.status = 'present') AS present,
         (SELECT COUNT(*) FROM attendance a WHERE a.theory_lesson_id = tl.id AND a.status = 'absent') AS absent,
         (SELECT COUNT(*) FROM attendance a WHERE a.theory_lesson_id = tl.id AND a.status = 'absent_excused') AS excused
  FROM theory_lessons tl
  JOIN groups g ON g.id = tl.group_id
  LEFT JOIN employees e ON e.id = tl.teacher_id

  UNION ALL

  SELECT 'practice', pl.id, pl.lesson_date, pl.start_time, pl.end_time, pl.hours, pl.topic, pl.description, pl.status,
         pl.spot, ts.address, NULL,
         g.id, g.name, g.category, 0,
         e.id, e.last_name, e.first_name, e.middle_name,
         s.id, s.last_name, s.first_name, s.middle_name,
         v.id, v.brand, v.model, v.plate, ts.id, ts.name,
         (SELECT COUNT(*) FROM attendance a WHERE a.practice_lesson_id = pl.id AND a.status = 'present'),
         (SELECT COUNT(*) FROM attendance a WHERE a.practice_lesson_id = pl.id AND a.status = 'absent'),
         (SELECT COUNT(*) FROM attendance a WHERE a.practice_lesson_id = pl.id AND a.status = 'absent_excused')
  FROM practice_lessons pl
  JOIN students s ON s.id = pl.student_id
  LEFT JOIN groups g ON g.id = s.group_id
  LEFT JOIN employees e ON e.id = pl.instructor_id
  LEFT JOIN vehicles v ON v.id = pl.vehicle_id
  LEFT JOIN training_sites ts ON ts.id = pl.site_id
)
WHERE (@kind = '' OR kind = @kind) AND (@id = 0 OR id = @id)
  AND (@from = '' OR lesson_date >= @from) AND (@to = '' OR lesson_date <= @to)
  AND (@gid = 0 OR group_id = @gid) AND (@pid = 0 OR person_id = @pid)
  AND (@sid = 0 OR student_id = @sid) AND (@st = '' OR status = @st)
ORDER BY lesson_date, start_time, kind, id`

func (r *trainingRepo) ListStaffLessons(ctx context.Context, f StaffLessonFilter) ([]model.StaffLessonRow, error) {
	rows, err := r.db.QueryContext(ctx, staffLessonsSQL,
		sql.Named("kind", f.Kind), sql.Named("id", f.ID),
		sql.Named("from", f.From), sql.Named("to", f.To),
		sql.Named("gid", f.GroupID), sql.Named("pid", f.PersonID),
		sql.Named("sid", f.StudentID), sql.Named("st", f.Status))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.StaffLessonRow
	for rows.Next() {
		var l model.StaffLessonRow
		if err := rows.Scan(
			&l.Kind, &l.ID, &l.Date, &l.StartTime, &l.EndTime, &l.Hours, &l.Topic, &l.Description, &l.Status,
			&l.Location, &l.Address, &l.Format,
			&l.GroupID, &l.GroupName, &l.GroupCategory, &l.StudentsCount,
			&l.PersonID, &l.PersonLast, &l.PersonFirst, &l.PersonMiddle,
			&l.StudentID, &l.StudentLast, &l.StudentFirst, &l.StudentMiddle,
			&l.VehicleID, &l.VehicleBrand, &l.VehicleModel, &l.VehiclePlate, &l.SiteID, &l.SiteName,
			&l.Present, &l.Absent, &l.Excused,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *trainingRepo) CreateTheoryLesson(ctx context.Context, l model.TheoryLesson) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO theory_lessons (group_id, teacher_id, topic, description, lesson_date, start_time, end_time,
		                             hours, location, address, format, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'planned')`,
		l.GroupID, l.TeacherID, l.Topic, l.Description, l.Date, l.StartTime, l.EndTime,
		l.Hours, l.Location, l.Address, l.Format)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *trainingRepo) CreatePracticeLesson(ctx context.Context, l model.PracticeLesson) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO practice_lessons (student_id, instructor_id, vehicle_id, site_id, topic, description,
		                               lesson_date, start_time, end_time, hours, spot, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'planned')`,
		l.StudentID, l.InstructorID, l.VehicleID, l.SiteID, l.Topic, l.Description,
		l.Date, l.StartTime, l.EndTime, l.Hours, l.Spot)
	if err != nil {
		return 0, mapUnique(err)
	}
	return res.LastInsertId()
}

func (r *trainingRepo) UpdateTheoryLesson(ctx context.Context, l model.TheoryLesson) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE theory_lessons SET topic = ?, description = ?, location = ?, address = ?, format = ? WHERE id = ?`,
		l.Topic, l.Description, l.Location, l.Address, l.Format, l.ID)
	return affected(res, err)
}

func (r *trainingRepo) UpdatePracticeLesson(ctx context.Context, l model.PracticeLesson) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE practice_lessons SET topic = ?, description = ?, spot = ?, site_id = ?, vehicle_id = ? WHERE id = ?`,
		l.Topic, l.Description, l.Spot, l.SiteID, l.VehicleID, l.ID)
	return affected(res, mapUnique(err))
}

// lessonTable защищает от подстановки чужого имени таблицы: допустимы только два значения.
func lessonTable(kind string) (string, error) {
	switch kind {
	case "theory":
		return "theory_lessons", nil
	case "practice":
		return "practice_lessons", nil
	}
	return "", apperror.Validation("Тип занятия: theory или practice")
}

func (r *trainingRepo) RescheduleLesson(ctx context.Context, kind string, id int64, date, start, end string, hours int) error {
	table, err := lessonTable(kind)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE `+table+` SET lesson_date = ?, start_time = ?, end_time = ?, hours = ? WHERE id = ?`,
		date, start, end, hours, id)
	return affected(res, err)
}

func (r *trainingRepo) SetLessonStatus(ctx context.Context, kind string, id int64, status string) error {
	table, err := lessonTable(kind)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `UPDATE `+table+` SET status = ? WHERE id = ?`, status, id)
	return affected(res, err)
}

// affected: общая проверка «обновилась ли хоть одна строка».
func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// Пересекающимися считаются занятия того же дня, у которых start < чужого end и end > чужого start:
// «встык» (20:00 и 20:00) пересечением не является. Отменённые занятия не мешают.
const conflictSQL = `
SELECT 'teacher' AS reason, 'theory' AS kind, tl.id AS id, tl.start_time AS st, tl.end_time AS en, tl.topic AS label
  FROM theory_lessons tl
 WHERE @tid <> 0 AND tl.teacher_id = @tid AND tl.lesson_date = @date AND tl.start_time < @end AND tl.end_time > @start
   AND tl.status <> 'cancelled' AND NOT (@xk = 'theory' AND tl.id = @xid)
UNION ALL
SELECT 'group', 'theory', tl.id, tl.start_time, tl.end_time, tl.topic
  FROM theory_lessons tl
 WHERE @gid <> 0 AND tl.group_id = @gid AND tl.lesson_date = @date AND tl.start_time < @end AND tl.end_time > @start
   AND tl.status <> 'cancelled' AND NOT (@xk = 'theory' AND tl.id = @xid)
UNION ALL
SELECT 'room', 'theory', tl.id, tl.start_time, tl.end_time, tl.topic
  FROM theory_lessons tl
 WHERE @loc <> '' AND tl.location = @loc AND tl.lesson_date = @date AND tl.start_time < @end AND tl.end_time > @start
   AND tl.status <> 'cancelled' AND NOT (@xk = 'theory' AND tl.id = @xid)
UNION ALL
SELECT 'student', 'theory', tl.id, tl.start_time, tl.end_time, tl.topic
  FROM theory_lessons tl
 WHERE @sid <> 0 AND tl.group_id = (SELECT group_id FROM students WHERE id = @sid)
   AND tl.lesson_date = @date AND tl.start_time < @end AND tl.end_time > @start
   AND tl.status <> 'cancelled' AND NOT (@xk = 'theory' AND tl.id = @xid)
UNION ALL
SELECT 'instructor', 'practice', pl.id, pl.start_time, pl.end_time, pl.topic
  FROM practice_lessons pl
 WHERE @iid <> 0 AND pl.instructor_id = @iid AND pl.lesson_date = @date AND pl.start_time < @end AND pl.end_time > @start
   AND pl.status <> 'cancelled' AND NOT (@xk = 'practice' AND pl.id = @xid)
UNION ALL
SELECT 'vehicle', 'practice', pl.id, pl.start_time, pl.end_time, pl.topic
  FROM practice_lessons pl
 WHERE @vid <> 0 AND pl.vehicle_id = @vid AND pl.lesson_date = @date AND pl.start_time < @end AND pl.end_time > @start
   AND pl.status <> 'cancelled' AND NOT (@xk = 'practice' AND pl.id = @xid)
UNION ALL
SELECT 'student', 'practice', pl.id, pl.start_time, pl.end_time, pl.topic
  FROM practice_lessons pl
 WHERE @sid <> 0 AND pl.student_id = @sid AND pl.lesson_date = @date AND pl.start_time < @end AND pl.end_time > @start
   AND pl.status <> 'cancelled' AND NOT (@xk = 'practice' AND pl.id = @xid)
UNION ALL
SELECT 'group_student', 'practice', pl.id, pl.start_time, pl.end_time, pl.topic
  FROM practice_lessons pl
 WHERE @gid <> 0 AND pl.student_id IN (SELECT id FROM students WHERE group_id = @gid AND status IN ('new', 'studying'))
   AND pl.lesson_date = @date AND pl.start_time < @end AND pl.end_time > @start
   AND pl.status <> 'cancelled' AND NOT (@xk = 'practice' AND pl.id = @xid)`

func (r *trainingRepo) FindConflicts(ctx context.Context, q ConflictQuery) ([]model.Conflict, error) {
	rows, err := r.db.QueryContext(ctx, conflictSQL,
		sql.Named("date", q.Date), sql.Named("start", q.Start), sql.Named("end", q.End),
		sql.Named("xk", q.ExcludeKind), sql.Named("xid", q.ExcludeID),
		sql.Named("tid", q.TeacherID), sql.Named("gid", q.GroupID), sql.Named("sid", q.StudentID),
		sql.Named("iid", q.InstructorID), sql.Named("vid", q.VehicleID), sql.Named("loc", q.Location))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Conflict
	for rows.Next() {
		var c model.Conflict
		if err := rows.Scan(&c.Reason, &c.Kind, &c.ID, &c.Start, &c.End, &c.Label); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *trainingRepo) WeeklyHoursNorm(ctx context.Context, employeeID int64) (int, error) {
	var norm int
	err := r.db.QueryRowContext(ctx, `SELECT weekly_hours_norm FROM employees WHERE id = ?`, employeeID).Scan(&norm)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, apperror.ErrNotFound
	}
	return norm, err
}
