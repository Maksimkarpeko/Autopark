package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

// IGradingStaffService — то, чего не хватало в бэкенде: отметки посещаемости,
// результаты обучения, итоги экзаменов и пересдачи. Ученические экраны читают
// эти же таблицы через GradingService, поэтому данные больше не берутся только из seed.
type IGradingStaffService interface {
	Attendance(ctx context.Context, actor Actor, kind string, lessonID int64) (*dto.AttendanceListResponse, error)
	SaveAttendance(ctx context.Context, actor Actor, kind string, lessonID int64, req dto.AttendanceRequest) (*dto.AttendanceListResponse, error)

	Results(ctx context.Context, actor Actor, q dto.ResultListQuery) (*dto.ResultListResponse, error)
	CreateResult(ctx context.Context, actor Actor, req dto.ResultRequest) (*dto.ResultResponse, error)
	UpdateResult(ctx context.Context, actor Actor, id int64, req dto.ResultRequest) (*dto.ResultResponse, error)
	DeleteResult(ctx context.Context, actor Actor, id int64) error

	Exams(ctx context.Context, actor Actor, q dto.ExamListQuery) (*dto.ExamListResponse, error)
	Exam(ctx context.Context, actor Actor, id int64) (*dto.ExamDetailResponse, error)
	CreateExam(ctx context.Context, actor Actor, req dto.ExamRequest) (*dto.StaffExamResponse, error)
	UpdateExam(ctx context.Context, actor Actor, id int64, req dto.ExamRequest) (*dto.StaffExamResponse, error)
	CancelExam(ctx context.Context, actor Actor, id int64) (*dto.StaffExamResponse, error)

	ExamResults(ctx context.Context, actor Actor, examID int64) (*dto.ExamResultListResponse, error)
	RecordExamResult(ctx context.Context, actor Actor, examID int64, req dto.ExamResultRequest) (*dto.ExamResultResponse, error)
	DeleteExamResult(ctx context.Context, actor Actor, id int64) error
}

type gradingStaffService struct {
	grading  repository.IGradingRepo
	lessons  repository.ITrainingRepo
	students repository.IStudentRepo
	users    repository.IUserRepo
}

func NewGradingStaffService(grading repository.IGradingRepo, lessons repository.ITrainingRepo,
	students repository.IStudentRepo, users repository.IUserRepo) IGradingStaffService {
	return &gradingStaffService{grading: grading, lessons: lessons, students: students, users: users}
}

var (
	attendanceStatuses = []string{"present", "absent_excused", "absent"}
	resultOutcomes     = []string{"passed", "failed", "pending"}
	examKinds          = []string{"internal_theory", "internal_practical", "gai"}
	examStatuses       = []string{"planned", "done", "cancelled"}
)

// gradingScope — кого видит сотрудник. nil-карты означают «все» (администратор).
type gradingScope struct {
	employeeID      *int64
	allowedStudents map[int64]bool
	allowedGroups   map[int64]bool
}

func (s *gradingStaffService) scopeOf(ctx context.Context, actor Actor) (*gradingScope, error) {
	sc := &gradingScope{}
	if actor.Role == model.RoleAdmin {
		return sc, nil
	}
	if actor.Role != model.RoleTeacher && actor.Role != model.RoleInstructor {
		return nil, apperror.ErrForbidden
	}
	u, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	if u.EmployeeID == nil {
		return nil, apperror.ErrForbidden
	}
	sc.employeeID = u.EmployeeID

	students, err := s.students.ListStudents(ctx, repository.StudentFilter{})
	if err != nil {
		return nil, err
	}
	sc.allowedStudents = make(map[int64]bool)
	sc.allowedGroups = make(map[int64]bool)

	if actor.Role == model.RoleInstructor {
		for _, st := range students {
			if st.InstructorID != nil && *st.InstructorID == *sc.employeeID {
				sc.allowedStudents[st.ID] = true
				if st.GroupID != nil {
					sc.allowedGroups[*st.GroupID] = true
				}
			}
		}
		return sc, nil
	}

	groups, err := s.lessons.ListGroups(ctx, repository.GroupFilter{TeacherID: *sc.employeeID})
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		sc.allowedGroups[g.ID] = true
	}
	for _, st := range students {
		if st.GroupID != nil && sc.allowedGroups[*st.GroupID] {
			sc.allowedStudents[st.ID] = true
		}
	}
	return sc, nil
}

func (sc *gradingScope) allowsStudent(id int64, groupID *int64) bool {
	if sc.allowedStudents == nil {
		return true
	}
	if sc.allowedStudents[id] {
		return true
	}
	return groupID != nil && sc.allowedGroups[*groupID]
}

func (sc *gradingScope) allowsGroup(id int64) bool {
	return sc.allowedGroups == nil || sc.allowedGroups[id]
}

// allowedKind: преподаватель — теория, инструктор — практика, администратор — всё.
func allowedKind(role, kind string) bool {
	switch role {
	case model.RoleAdmin:
		return true
	case model.RoleTeacher:
		return kind == "theory"
	case model.RoleInstructor:
		return kind == "practice"
	}
	return false
}

func (s *gradingStaffService) loadLesson(ctx context.Context, actor Actor, sc *gradingScope, kind string, id int64) (*model.StaffLessonRow, error) {
	if kind != "theory" && kind != "practice" {
		return nil, apperror.Validation("Тип занятия: theory или practice")
	}
	if !allowedKind(actor.Role, kind) {
		return nil, apperror.ErrForbidden
	}
	rows, err := s.lessons.ListStaffLessons(ctx, repository.StaffLessonFilter{Kind: kind, ID: id})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperror.ErrNotFound
	}
	l := &rows[0]
	if sc.employeeID != nil && (l.PersonID == nil || *l.PersonID != *sc.employeeID) {
		return nil, apperror.ErrForbidden
	}
	return l, nil
}

// ======================= Посещаемость =======================

func (s *gradingStaffService) Attendance(ctx context.Context, actor Actor, kind string, lessonID int64) (*dto.AttendanceListResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	lesson, err := s.loadLesson(ctx, actor, sc, kind, lessonID)
	if err != nil {
		return nil, err
	}
	rows, err := s.grading.ListAttendance(ctx, kind, lessonID)
	if err != nil {
		return nil, err
	}
	items := make([]dto.AttendanceItem, 0, len(rows))
	for _, a := range rows {
		if !sc.allowsStudent(a.StudentID, lesson.GroupID) {
			continue
		}
		items = append(items, dto.AttendanceItem{
			StudentID: a.StudentID, StudentName: strings.TrimSpace(a.StudentLast + " " + a.StudentFirst),
			Status: a.Status, Reason: a.Reason, Comment: a.Comment, MarkedAt: toRFC3339(a.MarkedAt),
		})
	}
	return &dto.AttendanceListResponse{LessonID: lessonID, Kind: kind, Items: items}, nil
}

func (s *gradingStaffService) SaveAttendance(ctx context.Context, actor Actor, kind string, lessonID int64, req dto.AttendanceRequest) (*dto.AttendanceListResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	lesson, err := s.loadLesson(ctx, actor, sc, kind, lessonID)
	if err != nil {
		return nil, err
	}
	if len(req.Items) == 0 {
		return nil, apperror.Validation("Нет отметок для сохранения")
	}

	items := make([]model.Attendance, 0, len(req.Items))
	for _, m := range req.Items {
		if !slices.Contains(attendanceStatuses, m.Status) {
			return nil, apperror.Validation("Статус посещаемости: present, absent_excused или absent")
		}
		st, err := s.students.GetStudent(ctx, m.StudentID)
		if err != nil {
			return nil, err
		}
		if !sc.allowsStudent(m.StudentID, st.GroupID) {
			return nil, apperror.ErrForbidden
		}
		if kind == "theory" {
			if st.GroupID == nil || lesson.GroupID == nil || *st.GroupID != *lesson.GroupID {
				return nil, apperror.Validation("Учащийся не входит в группу занятия")
			}
		} else if lesson.StudentID == nil || *lesson.StudentID != m.StudentID {
			return nil, apperror.Validation("Учащийся не закреплён за этим вождением")
		}

		a := model.Attendance{StudentID: m.StudentID, Status: m.Status, MarkedBy: sc.employeeID}
		if m.Reason != "" {
			a.Reason = &m.Reason
		}
		if m.Comment != "" {
			a.Comment = &m.Comment
		}
		items = append(items, a)
	}
	if err := s.grading.SaveAttendance(ctx, kind, lessonID, items, sc.employeeID); err != nil {
		return nil, err
	}
	return s.Attendance(ctx, actor, kind, lessonID)
}

// ======================= Результаты обучения =======================

func (s *gradingStaffService) toResultResponse(r model.TrainingResultFull) dto.ResultResponse {
	var lessonID *int64
	if r.TheoryLessonID != nil {
		lessonID = r.TheoryLessonID
	} else {
		lessonID = r.PracticeLessonID
	}
	return dto.ResultResponse{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Kind: r.Kind,
		LessonID: lessonID, Date: r.Date, Title: r.Title, Subtitle: r.Subtitle,
		Outcome: r.Outcome, Grade: r.Grade, Comment: r.Comment, RecordedAt: toRFC3339(r.RecordedAt),
	}
}

func (s *gradingStaffService) Results(ctx context.Context, actor Actor, q dto.ResultListQuery) (*dto.ResultListResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	if q.Kind != "" && (q.Kind != "theory" && q.Kind != "practice") {
		return nil, apperror.Validation("Тип результата: theory или practice")
	}
	rows, err := s.grading.ListResults(ctx, q.StudentID, q.Kind, q.From, q.To)
	if err != nil {
		return nil, err
	}
	visible := make([]dto.ResultResponse, 0, len(rows))
	for _, r := range rows {
		if q.StudentID == 0 { // явный фильтр по ученику уже проверен запросом
			st, err := s.students.GetStudent(ctx, r.StudentID)
			if err != nil {
				return nil, err
			}
			if !sc.allowsStudent(r.StudentID, st.GroupID) {
				continue
			}
		}
		visible = append(visible, s.toResultResponse(r))
	}
	chunk, total, page, size := paginate(visible, q.Page, q.PageSize)
	return &dto.ResultListResponse{Items: chunk, Total: total, Page: page, PageSize: size}, nil
}

func (s *gradingStaffService) buildResult(ctx context.Context, actor Actor, req dto.ResultRequest, id int64) (model.TrainingResult, error) {
	if !allowedKind(actor.Role, req.Kind) {
		return model.TrainingResult{}, apperror.ErrForbidden
	}
	if req.Kind != "theory" && req.Kind != "practice" {
		return model.TrainingResult{}, apperror.Validation("Тип результата: theory или practice")
	}
	if !slices.Contains(resultOutcomes, req.Outcome) {
		return model.TrainingResult{}, apperror.Validation("Исход: passed, failed или pending")
	}
	if _, err := time.Parse(dateLayout, req.Date); err != nil {
		return model.TrainingResult{}, apperror.Validation("Дата в формате ГГГГ-ММ-ДД")
	}
	if strings.TrimSpace(req.Title) == "" {
		return model.TrainingResult{}, apperror.Validation("Укажите название результата")
	}
	st, err := s.students.GetStudent(ctx, req.StudentID)
	if err != nil {
		return model.TrainingResult{}, err
	}
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return model.TrainingResult{}, err
	}
	if !sc.allowsStudent(req.StudentID, st.GroupID) {
		return model.TrainingResult{}, apperror.ErrForbidden
	}

	r := model.TrainingResult{
		ID: id, StudentID: req.StudentID, Kind: req.Kind, Date: req.Date,
		Title: strings.TrimSpace(req.Title), Outcome: req.Outcome, RecordedBy: sc.employeeID,
	}
	if req.Subtitle != "" {
		r.Subtitle = &req.Subtitle
	}
	if req.Grade != "" {
		r.Grade = &req.Grade
	}
	if req.Comment != "" {
		r.Comment = &req.Comment
	}
	if req.LessonID != 0 {
		lesson, err := s.loadLesson(ctx, actor, sc, req.Kind, req.LessonID)
		if err != nil {
			return model.TrainingResult{}, err
		}
		if req.Kind == "theory" {
			r.TheoryLessonID = &lesson.ID
		} else {
			r.PracticeLessonID = &lesson.ID
		}
	}
	return r, nil
}

func (s *gradingStaffService) CreateResult(ctx context.Context, actor Actor, req dto.ResultRequest) (*dto.ResultResponse, error) {
	r, err := s.buildResult(ctx, actor, req, 0)
	if err != nil {
		return nil, err
	}
	id, err := s.grading.CreateResult(ctx, r)
	if err != nil {
		return nil, err
	}
	created, err := s.grading.GetResult(ctx, id)
	if err != nil {
		return nil, err
	}
	out := s.toResultResponse(*created)
	return &out, nil
}

func (s *gradingStaffService) UpdateResult(ctx context.Context, actor Actor, id int64, req dto.ResultRequest) (*dto.ResultResponse, error) {
	old, err := s.grading.GetResult(ctx, id)
	if err != nil {
		return nil, err
	}
	if !allowedKind(actor.Role, old.Kind) || !allowedKind(actor.Role, req.Kind) {
		return nil, apperror.ErrForbidden
	}
	r, err := s.buildResult(ctx, actor, req, id)
	if err != nil {
		return nil, err
	}
	if err := s.grading.UpdateResult(ctx, r); err != nil {
		return nil, err
	}
	updated, err := s.grading.GetResult(ctx, id)
	if err != nil {
		return nil, err
	}
	out := s.toResultResponse(*updated)
	return &out, nil
}

func (s *gradingStaffService) DeleteResult(ctx context.Context, actor Actor, id int64) error {
	r, err := s.grading.GetResult(ctx, id)
	if err != nil {
		return err
	}
	if !allowedKind(actor.Role, r.Kind) {
		return apperror.ErrForbidden
	}
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return err
	}
	st, err := s.students.GetStudent(ctx, r.StudentID)
	if err != nil {
		return err
	}
	if !sc.allowsStudent(r.StudentID, st.GroupID) {
		return apperror.ErrForbidden
	}
	return s.grading.DeleteResult(ctx, id)
}

// ======================= Экзамены =======================

func (s *gradingStaffService) toExamResponse(e model.ExamFull) dto.StaffExamResponse {
	return dto.StaffExamResponse{
		ID: e.ID, GroupID: e.GroupID, GroupName: e.GroupName, StudentsCount: e.StudentsCount,
		Kind: e.Kind, Title: e.Title, ShortTitle: e.ShortTitle, Summary: e.Summary,
		Description: e.Description, Stage: e.Stage, Session: e.Session, Date: e.Date,
		StartTime: e.StartTime, Location: e.Location, LocationNote: e.LocationNote,
		QuestionsCount: e.QuestionsCount, MaxErrors: e.MaxErrors, ArrivalMinutes: e.ArrivalMinutes,
		CommissionChair: e.CommissionChair, Notice: e.Notice, Status: e.Status, ResultsCount: e.ResultsCount,
	}
}

func (s *gradingStaffService) Exams(ctx context.Context, actor Actor, q dto.ExamListQuery) (*dto.ExamListResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	rows, err := s.grading.ListExams(ctx, q.GroupID, q.Kind, q.Status, q.From, q.To)
	if err != nil {
		return nil, err
	}
	visible := make([]dto.StaffExamResponse, 0, len(rows))
	for _, e := range rows {
		if sc.allowsGroup(e.GroupID) {
			visible = append(visible, s.toExamResponse(e))
		}
	}
	chunk, total, page, size := paginate(visible, q.Page, q.PageSize)
	return &dto.ExamListResponse{Items: chunk, Total: total, Page: page, PageSize: size}, nil
}

func (s *gradingStaffService) Exam(ctx context.Context, actor Actor, id int64) (*dto.ExamDetailResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	e, err := s.grading.GetExam(ctx, id)
	if err != nil {
		return nil, err
	}
	if !sc.allowsGroup(e.GroupID) {
		return nil, apperror.ErrForbidden
	}
	rows, err := s.grading.ListExamResults(ctx, id)
	if err != nil {
		return nil, err
	}
	results := make([]dto.ExamResultResponse, 0, len(rows))
	for _, r := range rows {
		results = append(results, s.toExamResultResponse(r))
	}
	return &dto.ExamDetailResponse{Exam: s.toExamResponse(*e), Results: results}, nil
}

func (s *gradingStaffService) buildExam(ctx context.Context, req dto.ExamRequest, id int64) (model.Exam, error) {
	if !slices.Contains(examKinds, req.Kind) {
		return model.Exam{}, apperror.Validation("Тип экзамена: internal_theory, internal_practical или gai")
	}
	if _, err := time.Parse(dateLayout, req.Date); err != nil {
		return model.Exam{}, apperror.Validation("Дата в формате ГГГГ-ММ-ДД")
	}
	if _, err := time.Parse(timeLayout, req.StartTime); err != nil {
		return model.Exam{}, apperror.Validation("Время в формате ЧЧ:ММ")
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.ShortTitle) == "" {
		return model.Exam{}, apperror.Validation("Укажите название и краткое название экзамена")
	}
	if _, err := s.lessons.GetGroup(ctx, req.GroupID); err != nil {
		return model.Exam{}, err
	}
	status := req.Status
	if status == "" {
		status = "planned"
	}
	if !slices.Contains(examStatuses, status) {
		return model.Exam{}, apperror.Validation("Статус экзамена: planned, done или cancelled")
	}
	arrival := req.ArrivalMinutes
	if arrival == 0 {
		arrival = 15
	}
	e := model.Exam{
		ID: id, GroupID: req.GroupID, Kind: req.Kind, Title: strings.TrimSpace(req.Title),
		ShortTitle: strings.TrimSpace(req.ShortTitle), Date: req.Date, StartTime: req.StartTime,
		ArrivalMinutes: arrival, Status: status, QuestionsCount: req.QuestionsCount, MaxErrors: req.MaxErrors,
	}
	for _, p := range []struct {
		v string
		d **string
	}{
		{req.Summary, &e.Summary}, {req.Description, &e.Description}, {req.Stage, &e.Stage},
		{req.Session, &e.Session}, {req.Location, &e.Location}, {req.LocationNote, &e.LocationNote},
		{req.CommissionChair, &e.CommissionChair}, {req.Notice, &e.Notice},
	} {
		if p.v != "" {
			*p.d = &p.v
		}
	}
	return e, nil
}

func (s *gradingStaffService) CreateExam(ctx context.Context, actor Actor, req dto.ExamRequest) (*dto.StaffExamResponse, error) {
	if actor.Role != model.RoleAdmin {
		return nil, apperror.ErrForbidden
	}
	e, err := s.buildExam(ctx, req, 0)
	if err != nil {
		return nil, err
	}
	id, err := s.grading.CreateExam(ctx, e)
	if err != nil {
		return nil, err
	}
	created, err := s.grading.GetExam(ctx, id)
	if err != nil {
		return nil, err
	}
	out := s.toExamResponse(*created)
	return &out, nil
}

func (s *gradingStaffService) UpdateExam(ctx context.Context, actor Actor, id int64, req dto.ExamRequest) (*dto.StaffExamResponse, error) {
	if actor.Role != model.RoleAdmin {
		return nil, apperror.ErrForbidden
	}
	old, err := s.grading.GetExam(ctx, id)
	if err != nil {
		return nil, err
	}
	if old.Status == "done" {
		return nil, apperror.Conflict("EXAM_NOT_EDITABLE", "Экзамен уже проведён: изменить его нельзя")
	}
	e, err := s.buildExam(ctx, req, id)
	if err != nil {
		return nil, err
	}
	if err := s.grading.UpdateExam(ctx, e); err != nil {
		return nil, err
	}
	updated, err := s.grading.GetExam(ctx, id)
	if err != nil {
		return nil, err
	}
	out := s.toExamResponse(*updated)
	return &out, nil
}

func (s *gradingStaffService) CancelExam(ctx context.Context, actor Actor, id int64) (*dto.StaffExamResponse, error) {
	if actor.Role != model.RoleAdmin {
		return nil, apperror.ErrForbidden
	}
	e, err := s.grading.GetExam(ctx, id)
	if err != nil {
		return nil, err
	}
	if e.Status == "cancelled" {
		return nil, apperror.Conflict("EXAM_NOT_EDITABLE", "Экзамен уже отменён")
	}
	if err := s.grading.CancelExam(ctx, id); err != nil {
		return nil, err
	}
	e.Status = "cancelled"
	out := s.toExamResponse(*e)
	return &out, nil
}

// ======================= Итоги экзамена и пересдачи =======================

func (s *gradingStaffService) toExamResultResponse(r model.ExamResultRow) dto.ExamResultResponse {
	return dto.ExamResultResponse{
		ID: r.ID, ExamID: r.ExamID, StudentID: r.StudentID, StudentName: r.StudentName,
		AttemptNo: r.AttemptNo, Outcome: r.Outcome, Score: r.Score, Comment: r.Comment,
		RecordedAt: toRFC3339(r.RecordedAt),
	}
}

func (s *gradingStaffService) ExamResults(ctx context.Context, actor Actor, examID int64) (*dto.ExamResultListResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	e, err := s.grading.GetExam(ctx, examID)
	if err != nil {
		return nil, err
	}
	if !sc.allowsGroup(e.GroupID) {
		return nil, apperror.ErrForbidden
	}
	rows, err := s.grading.ListExamResults(ctx, examID)
	if err != nil {
		return nil, err
	}
	items := make([]dto.ExamResultResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, s.toExamResultResponse(r))
	}
	return &dto.ExamResultListResponse{ExamID: examID, Items: items}, nil
}

func (s *gradingStaffService) RecordExamResult(ctx context.Context, actor Actor, examID int64, req dto.ExamResultRequest) (*dto.ExamResultResponse, error) {
	sc, err := s.scopeOf(ctx, actor)
	if err != nil {
		return nil, err
	}
	e, err := s.grading.GetExam(ctx, examID)
	if err != nil {
		return nil, err
	}
	if !sc.allowsGroup(e.GroupID) {
		return nil, apperror.ErrForbidden
	}
	// преподаватель ведёт теорию, инструктор — практику, администратор — все виды
	if actor.Role == model.RoleTeacher && e.Kind != "internal_theory" {
		return nil, apperror.ErrForbidden
	}
	if actor.Role == model.RoleInstructor && e.Kind != "internal_practical" {
		return nil, apperror.ErrForbidden
	}
	if e.Status == "cancelled" {
		return nil, apperror.Conflict("EXAM_NOT_EDITABLE", "Экзамен отменён")
	}
	if req.Outcome != "passed" && req.Outcome != "failed" {
		return nil, apperror.Validation("Исход: passed или failed")
	}
	st, err := s.students.GetStudent(ctx, req.StudentID)
	if err != nil {
		return nil, err
	}
	if st.GroupID == nil || *st.GroupID != e.GroupID {
		return nil, apperror.Validation("Учащийся не входит в группу экзамена")
	}

	attempt := 1
	last, err := s.grading.LastExamResult(ctx, examID, req.StudentID)
	if err != nil {
		return nil, err
	}
	if last != nil {
		if last.Outcome == "passed" {
			return nil, apperror.Conflict("ALREADY_PASSED", "Экзамен уже сдан: пересдача не требуется")
		}
		attempt = last.AttemptNo + 1 // пересдача
	}

	r := model.ExamResult{
		ExamID: examID, StudentID: req.StudentID, AttemptNo: attempt,
		Outcome: req.Outcome, RecordedBy: sc.employeeID,
	}
	if req.Score != "" {
		r.Score = &req.Score
	}
	if req.Comment != "" {
		r.Comment = &req.Comment
	}
	id, err := s.grading.AddExamResult(ctx, r)
	if err != nil {
		return nil, err
	}
	// первая записанная попытка означает, что экзамен проведён
	if e.Status == "planned" {
		e.Status = "done"
		if err := s.grading.UpdateExam(ctx, e.Exam); err != nil {
			return nil, err
		}
	}
	created, err := s.grading.ListExamResults(ctx, examID)
	if err != nil {
		return nil, err
	}
	for _, row := range created {
		if row.ID == id {
			out := s.toExamResultResponse(row)
			return &out, nil
		}
	}
	return nil, apperror.ErrNotFound
}

func (s *gradingStaffService) DeleteExamResult(ctx context.Context, actor Actor, id int64) error {
	if actor.Role != model.RoleAdmin {
		return apperror.ErrForbidden
	}
	return s.grading.DeleteExamResult(ctx, id)
}
