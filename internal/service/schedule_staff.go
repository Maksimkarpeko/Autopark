package service

import (
	"context"
	"errors"
	"fmt"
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

const timeLayout = "15:04"

var (
	lessonKinds    = []string{"theory", "practice"}
	lessonStatuses = []string{"planned", "done", "cancelled"}
)

// lessonScope: кого и что видит сотрудник. Администратор — всё, преподаватель — свои лекции,
// инструктор — свою практику.
type lessonScope struct {
	kind       string // "" — любой вид
	employeeID int64  // 0 — без ограничения по сотруднику
}

func (s *scheduleService) scopeOf(ctx context.Context, actor Actor) (lessonScope, error) {
	switch actor.Role {
	case model.RoleAdmin:
		return lessonScope{}, nil
	case model.RoleTeacher, model.RoleInstructor:
		u, err := s.users.FindByID(ctx, actor.UserID)
		if err != nil {
			return lessonScope{}, err
		}
		if u.EmployeeID == nil {
			return lessonScope{}, apperror.ErrForbidden
		}
		kind := "theory"
		if actor.Role == model.RoleInstructor {
			kind = "practice"
		}
		return lessonScope{kind: kind, employeeID: *u.EmployeeID}, nil
	}
	return lessonScope{}, apperror.ErrForbidden
}

func (sc lessonScope) allows(r model.StaffLessonRow) bool {
	if sc.kind == "" {
		return true
	}
	return r.Kind == sc.kind && r.PersonID != nil && *r.PersonID == sc.employeeID
}

// loadLesson находит занятие и проверяет, что оно «своё» для этого сотрудника.
func (s *scheduleService) loadLesson(ctx context.Context, actor Actor, kind string, id int64) (*model.StaffLessonRow, error) {
	if !slices.Contains(lessonKinds, kind) {
		return nil, apperror.Validation("Тип занятия: theory или practice")
	}
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	rows, err := s.lessons.ListStaffLessons(ctx, repository.StaffLessonFilter{Kind: kind, ID: id})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperror.ErrNotFound
	}
	if !sc.allows(rows[0]) {
		return nil, apperror.ErrForbidden
	}
	return &rows[0], nil
}

func (s *scheduleService) respond(ctx context.Context, kind string, id int64) (*dto.StaffLessonResponse, error) {
	rows, err := s.lessons.ListStaffLessons(ctx, repository.StaffLessonFilter{Kind: kind, ID: id})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperror.ErrNotFound
	}
	resp := toStaffLesson(rows[0])
	return &resp, nil
}

// ======================= Просмотр =======================

func (s *scheduleService) ListLessons(ctx context.Context, actor Actor, q dto.LessonListQuery) (*dto.LessonListResponse, error) {
	if q.Kind != "" && !slices.Contains(lessonKinds, q.Kind) {
		return nil, apperror.Validation("Тип занятия: theory или practice")
	}
	if q.Status != "" && !slices.Contains(lessonStatuses, q.Status) {
		return nil, apperror.Validation("Статус занятия: planned, done или cancelled")
	}
	if q.From == "" && q.To == "" { // период не указан — текущая неделя
		q.From, q.To = weekBounds(time.Now())
	}
	for _, d := range []string{q.From, q.To} {
		if d == "" {
			continue
		}
		if _, err := time.Parse(dateLayout, d); err != nil {
			return nil, apperror.Validation("Даты периода в формате ГГГГ-ММ-ДД")
		}
	}
	if q.From != "" && q.To != "" && q.To < q.From {
		return nil, apperror.Validation("Конец периода раньше начала")
	}

	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	f := repository.StaffLessonFilter{
		Kind: q.Kind, From: q.From, To: q.To, Status: q.Status,
		GroupID: q.GroupID, PersonID: q.PersonID, StudentID: q.StudentID,
	}
	if sc.kind != "" { // преподаватель и инструктор не могут запросить чужое
		if q.Kind != "" && q.Kind != sc.kind {
			return nil, apperror.ErrForbidden
		}
		f.Kind = sc.kind
		f.PersonID = sc.employeeID
	}

	rows, err := s.lessons.ListStaffLessons(ctx, f)
	if err != nil {
		return nil, err
	}
	items := make([]dto.StaffLessonResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, toStaffLesson(r))
	}
	return &dto.LessonListResponse{From: q.From, To: q.To, Total: len(items), Items: items}, nil
}

func (s *scheduleService) StaffLesson(ctx context.Context, actor Actor, kind string, id int64) (*dto.StaffLessonResponse, error) {
	row, err := s.loadLesson(ctx, actor, kind, id)
	if err != nil {
		return nil, err
	}
	resp := toStaffLesson(*row)
	return &resp, nil
}

func (s *scheduleService) Workload(ctx context.Context, actor Actor, from, to string) (*dto.WorkloadResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	if sc.employeeID == 0 {
		return nil, apperror.Validation("Нагрузка считается для преподавателя или инструктора")
	}
	if from == "" && to == "" {
		from, to = weekBounds(time.Now())
	}
	rows, err := s.lessons.ListStaffLessons(ctx, repository.StaffLessonFilter{
		Kind: sc.kind, PersonID: sc.employeeID, From: from, To: to,
	})
	if err != nil {
		return nil, err
	}

	resp := &dto.WorkloadResponse{From: from, To: to}
	for _, r := range rows {
		if r.Status == "cancelled" {
			continue
		}
		mins := minutesBetween(r.StartTime, r.EndTime)
		resp.Lessons++
		resp.PlannedHours += r.Hours
		resp.PlannedMinutes += mins
		if r.Status == "done" {
			resp.DoneHours += r.Hours
			resp.DoneMinutes += mins
		}
	}
	norm, err := s.lessons.WeeklyHoursNorm(ctx, sc.employeeID)
	if err != nil {
		return nil, err
	}
	resp.NormHours = norm
	if norm > 0 {
		resp.LoadPercent = int(math.Round(float64(resp.PlannedHours) * 100 / float64(norm)))
	}
	return resp, nil
}

// ======================= Назначение занятия =======================

func (s *scheduleService) CreateLesson(ctx context.Context, actor Actor, kind string, req dto.LessonRequest) (*dto.StaffLessonResponse, error) {
	if !slices.Contains(lessonKinds, kind) {
		return nil, apperror.Validation("Тип занятия: theory или practice")
	}
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	if sc.kind != "" && sc.kind != kind {
		return nil, apperror.ErrForbidden // преподаватель не ставит вождение, инструктор — лекции
	}

	sl, err := parseSlot(req.Date, req.StartTime, req.EndTime, time.Now())
	if err != nil {
		return nil, err
	}
	topic, desc, err := lessonTexts(req)
	if err != nil {
		return nil, err
	}

	var id int64
	if kind == "theory" {
		id, err = s.createTheory(ctx, sc, sl, topic, desc, req)
	} else {
		id, err = s.createPractice(ctx, sc, sl, topic, desc, req)
	}
	if err != nil {
		return nil, err
	}
	return s.respond(ctx, kind, id)
}

func (s *scheduleService) createTheory(ctx context.Context, sc lessonScope, sl slot, topic string, desc *string, req dto.LessonRequest) (int64, error) {
	if req.GroupID == nil {
		return 0, apperror.Validation("Укажите группу (groupId)")
	}
	g, err := s.lessons.GetGroup(ctx, *req.GroupID)
	if errors.Is(err, apperror.ErrNotFound) {
		return 0, apperror.Validation("Группа не найдена")
	}
	if err != nil {
		return 0, err
	}
	if g.Status == "finished" {
		return 0, apperror.Validation("Группа уже завершила обучение")
	}

	teacherID := g.TeacherID
	if sc.employeeID != 0 { // преподаватель может ставить занятия только своим группам
		if g.TeacherID == nil || *g.TeacherID != sc.employeeID {
			return 0, apperror.ErrForbidden
		}
	} else if req.TeacherID != nil {
		teacherID = req.TeacherID
	}
	if teacherID == nil {
		return 0, apperror.Validation("У группы нет преподавателя: укажите teacherId")
	}
	if err := checkEmployee(ctx, s.users, teacherID, model.RoleTeacher, "Преподаватель"); err != nil {
		return 0, err
	}

	location := strings.TrimSpace(req.Location)
	if err := s.ensureFree(ctx, repository.ConflictQuery{
		Date: sl.date, Start: sl.start, End: sl.end,
		TeacherID: *teacherID, GroupID: g.ID, Location: location,
	}); err != nil {
		return 0, err
	}

	return s.lessons.CreateTheoryLesson(ctx, model.TheoryLesson{
		GroupID: g.ID, TeacherID: teacherID, Topic: topic, Description: desc,
		Date: sl.date, StartTime: sl.start, EndTime: sl.end, Hours: sl.hours,
		Location: emptyToNil(location), Address: emptyToNil(strings.TrimSpace(req.Address)),
		Format: emptyToNil(strings.TrimSpace(req.Format)),
	})
}

func (s *scheduleService) createPractice(ctx context.Context, sc lessonScope, sl slot, topic string, desc *string, req dto.LessonRequest) (int64, error) {
	if req.StudentID == nil {
		return 0, apperror.Validation("Укажите учащегося (studentId)")
	}
	st, err := s.students.GetStudent(ctx, *req.StudentID)
	if errors.Is(err, apperror.ErrNotFound) {
		return 0, apperror.Validation("Учащийся не найден")
	}
	if err != nil {
		return 0, err
	}
	if st.Status != model.StatusStudying && st.Status != model.StatusNew {
		return 0, apperror.Validation("Учащийся не обучается")
	}

	instructorID := st.InstructorID
	if sc.employeeID != 0 { // инструктор ставит вождение только своим учащимся
		if st.InstructorID == nil || *st.InstructorID != sc.employeeID {
			return 0, apperror.ErrForbidden
		}
	} else if req.InstructorID != nil {
		instructorID = req.InstructorID
	}
	if instructorID == nil {
		return 0, apperror.Validation("Учащемуся не назначен инструктор: укажите instructorId")
	}
	if err := checkEmployee(ctx, s.users, instructorID, model.RoleInstructor, "Инструктор"); err != nil {
		return 0, err
	}

	vehicleID := req.VehicleID
	if vehicleID == nil {
		vehicleID = st.VehicleID
	}
	if vehicleID == nil {
		return 0, apperror.Validation("Укажите автомобиль (vehicleId)")
	}
	if err := s.requireActiveVehicle(ctx, *vehicleID); err != nil {
		return 0, err
	}

	siteID := req.SiteID
	if siteID == nil && st.GroupID != nil {
		if g, err := s.lessons.GetGroup(ctx, *st.GroupID); err == nil {
			siteID = g.SiteID // по умолчанию — площадка группы
		}
	}

	if err := s.ensureFree(ctx, repository.ConflictQuery{
		Date: sl.date, Start: sl.start, End: sl.end,
		InstructorID: *instructorID, VehicleID: *vehicleID, StudentID: st.ID,
	}); err != nil {
		return 0, err
	}

	return s.lessons.CreatePracticeLesson(ctx, model.PracticeLesson{
		StudentID: st.ID, InstructorID: instructorID, VehicleID: vehicleID, SiteID: siteID,
		Topic: topic, Description: desc, Date: sl.date, StartTime: sl.start, EndTime: sl.end, Hours: sl.hours,
		Spot: emptyToNil(strings.TrimSpace(req.Location)),
	})
}

// ======================= Изменить, перенести, отменить =======================

// UpdateLesson — «Изменить тему». Пустые location/address/format/siteId означают «не менять».
func (s *scheduleService) UpdateLesson(ctx context.Context, actor Actor, kind string, id int64, req dto.LessonRequest) (*dto.StaffLessonResponse, error) {
	row, err := s.loadLesson(ctx, actor, kind, id)
	if err != nil {
		return nil, err
	}
	if row.Status == "cancelled" {
		return nil, apperror.ErrLessonNotEditable
	}
	topic, desc, err := lessonTexts(req)
	if err != nil {
		return nil, err
	}
	planned := row.Status == "planned" // у проведённого занятия можно править только тему и описание

	if kind == "theory" {
		location, address, format := row.Location, row.Address, row.Format
		if planned {
			location = keepIfEmpty(req.Location, row.Location)
			address = keepIfEmpty(req.Address, row.Address)
			format = keepIfEmpty(req.Format, row.Format)
			if deref(location) != deref(row.Location) { // сменили аудиторию — она может быть занята
				if err := s.ensureFree(ctx, repository.ConflictQuery{
					Date: row.Date, Start: row.StartTime, End: row.EndTime, Location: deref(location),
					ExcludeKind: kind, ExcludeID: id,
				}); err != nil {
					return nil, err
				}
			}
		}
		err = s.lessons.UpdateTheoryLesson(ctx, model.TheoryLesson{
			ID: id, Topic: topic, Description: desc, Location: location, Address: address, Format: format,
		})
	} else {
		spot, siteID, vehicleID := row.Location, row.SiteID, row.VehicleID
		if planned {
			spot = keepIfEmpty(req.Location, row.Location)
			if req.SiteID != nil {
				siteID = req.SiteID
			}
			if req.VehicleID != nil && (row.VehicleID == nil || *req.VehicleID != *row.VehicleID) {
				if err := s.requireActiveVehicle(ctx, *req.VehicleID); err != nil {
					return nil, err
				}
				if err := s.ensureFree(ctx, repository.ConflictQuery{
					Date: row.Date, Start: row.StartTime, End: row.EndTime, VehicleID: *req.VehicleID,
					ExcludeKind: kind, ExcludeID: id,
				}); err != nil {
					return nil, err
				}
				vehicleID = req.VehicleID
			}
		}
		err = s.lessons.UpdatePracticeLesson(ctx, model.PracticeLesson{
			ID: id, Topic: topic, Description: desc, Spot: spot, SiteID: siteID, VehicleID: vehicleID,
		})
	}
	if err != nil {
		return nil, err
	}
	return s.respond(ctx, kind, id)
}

// RescheduleLesson — «Перенести»: то же занятие на новое время, с проверкой пересечений.
func (s *scheduleService) RescheduleLesson(ctx context.Context, actor Actor, kind string, id int64, req dto.RescheduleRequest) (*dto.StaffLessonResponse, error) {
	row, err := s.loadLesson(ctx, actor, kind, id)
	if err != nil {
		return nil, err
	}
	if row.Status != "planned" {
		return nil, apperror.ErrLessonNotEditable
	}
	sl, err := parseSlot(req.Date, req.StartTime, req.EndTime, time.Now())
	if err != nil {
		return nil, err
	}

	q := repository.ConflictQuery{
		Date: sl.date, Start: sl.start, End: sl.end, ExcludeKind: kind, ExcludeID: id,
	}
	if kind == "theory" {
		q.TeacherID, q.GroupID, q.Location = deref(row.PersonID), deref(row.GroupID), deref(row.Location)
	} else {
		q.InstructorID, q.VehicleID, q.StudentID = deref(row.PersonID), deref(row.VehicleID), deref(row.StudentID)
	}
	if err := s.ensureFree(ctx, q); err != nil {
		return nil, err
	}

	if err := s.lessons.RescheduleLesson(ctx, kind, id, sl.date, sl.start, sl.end, sl.hours); err != nil {
		return nil, err
	}
	return s.respond(ctx, kind, id)
}

func (s *scheduleService) CancelLesson(ctx context.Context, actor Actor, kind string, id int64) (*dto.StaffLessonResponse, error) {
	row, err := s.loadLesson(ctx, actor, kind, id)
	if err != nil {
		return nil, err
	}
	if row.Status != "planned" {
		return nil, apperror.ErrLessonNotEditable
	}
	if err := s.lessons.SetLessonStatus(ctx, kind, id, "cancelled"); err != nil {
		return nil, err
	}
	return s.respond(ctx, kind, id)
}

// ======================= Вспомогательное =======================

func (s *scheduleService) requireActiveVehicle(ctx context.Context, id int64) error {
	v, err := s.vehicles.GetVehicle(ctx, id)
	if errors.Is(err, apperror.ErrNotFound) {
		return apperror.Validation("Автомобиль не найден")
	}
	if err != nil {
		return err
	}
	if v.Status != "active" {
		return apperror.Validation("Автомобиль не в строю (статус: " + v.Status + ")")
	}
	return nil
}

func (s *scheduleService) ensureFree(ctx context.Context, q repository.ConflictQuery) error {
	found, err := s.lessons.FindConflicts(ctx, q)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return nil
	}
	return apperror.Conflict("SCHEDULE_CONFLICT", conflictMessage(found))
}

var conflictText = map[string]string{
	"teacher":       "преподаватель занят",
	"group":         "у группы уже есть занятие",
	"room":          "аудитория занята",
	"student":       "у учащегося в это время другое занятие",
	"instructor":    "инструктор занят",
	"vehicle":       "автомобиль занят",
	"group_student": "у учащихся группы в это время вождение",
}

func conflictMessage(list []model.Conflict) string {
	seen := map[string]bool{}
	var parts []string
	for _, c := range list {
		if seen[c.Reason] {
			continue
		}
		seen[c.Reason] = true
		parts = append(parts, fmt.Sprintf("%s (%s–%s)", conflictText[c.Reason], c.Start, c.End))
	}
	return "Расписание пересекается: " + strings.Join(parts, "; ")
}

// slot — проверенный и нормализованный интервал занятия.
type slot struct {
	date, start, end string
	minutes, hours   int
}

func parseSlot(date, start, end string, now time.Time) (slot, error) {
	d, err := time.Parse(dateLayout, strings.TrimSpace(date))
	if err != nil {
		return slot{}, apperror.Validation("Дата в формате ГГГГ-ММ-ДД")
	}
	st, err1 := time.Parse(timeLayout, strings.TrimSpace(start))
	en, err2 := time.Parse(timeLayout, strings.TrimSpace(end))
	if err1 != nil || err2 != nil {
		return slot{}, apperror.Validation("Время в формате ЧЧ:ММ")
	}

	sl := slot{date: d.Format(dateLayout), start: st.Format(timeLayout), end: en.Format(timeLayout)}
	sl.minutes = int(en.Sub(st).Minutes())

	switch {
	case sl.minutes <= 0:
		return slot{}, apperror.Validation("Окончание должно быть позже начала")
	case sl.minutes < 45 || sl.minutes > 240:
		return slot{}, apperror.Validation("Длительность занятия: от 45 минут до 4 часов")
	case sl.start < "07:00" || sl.end > "22:00":
		return slot{}, apperror.Validation("Занятия проводятся с 07:00 до 22:00")
	}

	begin, err := time.ParseInLocation(nowLayout, sl.date+" "+sl.start, time.Local)
	if err != nil {
		return slot{}, apperror.Validation("Некорректные дата и время")
	}
	if begin.Before(now) {
		return slot{}, apperror.Validation("Нельзя назначить занятие в прошлом")
	}

	sl.hours = max(1, int(math.Round(float64(sl.minutes)/45))) // академический час = 45 минут
	return sl, nil
}

func lessonTexts(req dto.LessonRequest) (string, *string, error) {
	topic, desc := strings.TrimSpace(req.Topic), strings.TrimSpace(req.Description)
	if topic == "" || utf8.RuneCountInString(topic) > 200 {
		return "", nil, apperror.Validation("Тема занятия: от 1 до 200 символов")
	}
	if utf8.RuneCountInString(desc) > 1000 {
		return "", nil, apperror.Validation("Описание слишком длинное (максимум 1000 символов)")
	}
	return topic, emptyToNil(desc), nil
}

// keepIfEmpty: пустое значение в запросе = «оставить как было».
func keepIfEmpty(newVal string, old *string) *string {
	if v := strings.TrimSpace(newVal); v != "" {
		return &v
	}
	return old
}

// weekBounds — понедельник и воскресенье недели, в которую входит день now.
func weekBounds(now time.Time) (string, string) {
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	mon := now.AddDate(0, 0, -(wd - 1))
	return mon.Format(dateLayout), mon.AddDate(0, 0, 6).Format(dateLayout)
}

func toStaffLesson(r model.StaffLessonRow) dto.StaffLessonResponse {
	marks := r.Present + r.Absent + r.Excused
	resp := dto.StaffLessonResponse{
		ID: r.ID, Kind: r.Kind, Date: r.Date, StartTime: r.StartTime, EndTime: r.EndTime,
		DurationMinutes: minutesBetween(r.StartTime, r.EndTime), Hours: r.Hours,
		Topic: r.Topic, Description: r.Description, Status: r.Status, Format: r.Format,
		Attendance: dto.AttendanceCounts{Present: r.Present, Absent: r.Absent, Excused: r.Excused, Marked: marks},
	}

	if r.Kind == "theory" {
		resp.Place = dto.LessonPlace{Name: r.Location, Address: r.Address}
		resp.JournalFilled = r.StudentsCount > 0 && marks >= r.StudentsCount
	} else {
		name := strings.TrimSpace(deref(r.SiteName))
		if spot := deref(r.Location); spot != "" {
			if name != "" {
				name += ", "
			}
			name += spot
		}
		resp.Place = dto.LessonPlace{Name: emptyToNil(name), Address: r.Address}
		resp.JournalFilled = marks > 0
	}

	if r.GroupID != nil && r.GroupName != nil {
		resp.Group = &dto.GroupBrief{
			ID: *r.GroupID, Name: *r.GroupName, Category: deref(r.GroupCategory), StudentsCount: r.StudentsCount,
		}
	}
	if r.PersonID != nil && r.PersonLast != nil {
		resp.Staff = &dto.RefResponse{
			ID: *r.PersonID, Name: shortName(*r.PersonLast, deref(r.PersonFirst), r.PersonMiddle),
		}
	}
	if r.StudentID != nil && r.StudentLast != nil {
		resp.Student = &dto.RefResponse{
			ID: *r.StudentID, Name: shortName(*r.StudentLast, deref(r.StudentFirst), r.StudentMiddle),
		}
	}
	if r.VehicleID != nil && r.VehiclePlate != nil {
		resp.Vehicle = &dto.VehicleRef{
			ID:    *r.VehicleID,
			Model: strings.TrimSpace(deref(r.VehicleBrand) + " " + deref(r.VehicleModel)),
			Plate: *r.VehiclePlate,
		}
	}
	if r.SiteID != nil && r.SiteName != nil {
		resp.Site = &dto.RefResponse{ID: *r.SiteID, Name: *r.SiteName}
	}
	return resp
}
