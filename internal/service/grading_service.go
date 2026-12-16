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

type IGradingService interface {
	NextExam(ctx context.Context, userID int64) (*dto.NextExamResponse, error)
	Exams(ctx context.Context, userID int64) (*dto.ExamsResponse, error)
	Results(ctx context.Context, userID int64, typ string) (*dto.ResultsResponse, error)
}

type gradingService struct {
	students repository.IStudentRepo
	training repository.ITrainingRepo
}

func NewGradingService(students repository.IStudentRepo, training repository.ITrainingRepo) IGradingService {
	return &gradingService{students: students, training: training}
}

func (s *gradingService) Exams(ctx context.Context, userID int64) (*dto.ExamsResponse, error) {
	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	confirmed, err := s.students.IsAdmissionConfirmed(ctx, sid)
	if err != nil {
		return nil, err
	}
	rows, err := s.training.ListExams(ctx, sid)
	if err != nil {
		return nil, err
	}
	return &dto.ExamsResponse{AdmissionConfirmed: confirmed, Items: buildExams(rows)}, nil
}

func (s *gradingService) NextExam(ctx context.Context, userID int64) (*dto.NextExamResponse, error) {
	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.training.ListExams(ctx, sid)
	if err != nil {
		return nil, err
	}
	now := time.Now().Format(nowLayout)
	for _, e := range buildExams(rows) { // уже отсортированы по дате
		if isUpcoming(e, now) {
			exam := e
			return &dto.NextExamResponse{Exam: &exam}, nil
		}
	}
	return &dto.NextExamResponse{}, nil
}

func (s *gradingService) Results(ctx context.Context, userID int64, typ string) (*dto.ResultsResponse, error) {
	if typ == "" {
		typ = "all"
	}
	if !slices.Contains([]string{"all", "theory", "practice", "exam"}, typ) {
		return nil, apperror.Validation("Параметр type: all, theory, practice или exam")
	}

	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	training, err := s.training.ListTrainingResults(ctx, sid)
	if err != nil {
		return nil, err
	}
	examRows, err := s.training.ListExams(ctx, sid)
	if err != nil {
		return nil, err
	}

	var done, pending []dto.ResultItem
	updated := "" // самое свежее время внесения результата

	for _, t := range training {
		item := dto.ResultItem{
			Date: t.Date, Kind: t.Kind, Title: t.Title, Subtitle: t.Subtitle,
			Outcome: t.Outcome, Grade: t.Grade, Comment: t.Comment,
		}
		if t.Outcome == "pending" {
			pending = append(pending, item)
			continue
		}
		done = append(done, item)
		updated = max(updated, t.RecordedAt)
	}

	// Экзамены: с результатом — в «сдано/не сдано»; ближайший без результата — «ожидается»
	now := time.Now().Format(nowLayout)
	nextTaken := false
	for i, e := range buildExams(examRows) {
		r := examRows[i]
		item := dto.ResultItem{
			Date: e.Date, Kind: "exam", Title: e.ShortTitle, Subtitle: e.Summary,
			Grade: e.Score, Comment: e.ResultComment,
		}
		switch {
		case r.Outcome != nil:
			item.Outcome = *r.Outcome
			done = append(done, item)
			updated = max(updated, deref(r.RecordedAt))
		case !nextTaken && isUpcoming(e, now):
			nextTaken = true
			item.Outcome = "pending"
			pending = append(pending, item)
		}
	}

	// Сданные: свежие сверху. Ожидаемые: в конце, по возрастанию даты.
	slices.SortStableFunc(done, func(a, b dto.ResultItem) int { return strings.Compare(b.Date, a.Date) })
	slices.SortStableFunc(pending, func(a, b dto.ResultItem) int { return strings.Compare(a.Date, b.Date) })
	all := append(slices.Clone(done), pending...)

	// Счётчики — по всем результатам, независимо от выбранной вкладки
	sum := dto.ResultsSummary{Total: len(all)}
	for _, it := range all {
		switch it.Outcome {
		case "passed":
			sum.Passed++
		case "failed":
			sum.Failed++
		default:
			sum.Pending++
		}
	}

	items := make([]dto.ResultItem, 0, len(all))
	for _, it := range all {
		if typ == "all" || it.Kind == typ {
			items = append(items, it)
		}
	}

	return &dto.ResultsResponse{Type: typ, Summary: sum, UpdatedAt: toRFC3339(updated), Items: items}, nil
}

// buildExams превращает строки из базы в DTO и вычисляет статус допуска каждого экзамена.
func buildExams(rows []model.ExamRow) []dto.ExamResponse {
	out := make([]dto.ExamResponse, 0, len(rows))
	prevPassed := true // сданы ли все внутренние экзамены, что были до текущего

	for _, r := range rows {
		out = append(out, dto.ExamResponse{
			ID: r.ID, Kind: r.Kind, Title: r.Title, ShortTitle: r.ShortTitle,
			Summary: r.Summary, Description: r.Description, Stage: r.Stage, Session: r.Session,
			Date: r.Date, StartTime: r.StartTime, Location: r.Location, LocationNote: r.LocationNote,
			QuestionsCount: r.QuestionsCount, MaxErrors: r.MaxErrors, ArrivalMinutes: r.ArrivalMinutes,
			CommissionChair: r.CommissionChair, Notice: r.Notice, Status: r.Status,
			Admission: examAdmission(r, prevPassed),
			Attempt:   r.Attempt, Score: r.Score, ResultComment: r.ResultComment,
		})
		if r.Kind != "gai" {
			prevPassed = prevPassed && deref(r.Outcome) == "passed"
		}
	}
	return out
}

// examAdmission — статус допуска для «таблицы сессий».
func examAdmission(r model.ExamRow, prevPassed bool) string {
	switch {
	case r.Outcome != nil && *r.Outcome == "passed":
		return "passed"
	case r.Outcome != nil:
		return "failed"
	case r.Status == "cancelled":
		return "cancelled"
	case r.Kind == "gai" && prevPassed:
		return "admitted"
	case r.Kind == "gai":
		return "awaiting_admission" // сначала нужно сдать внутренние экзамены
	default:
		return "scheduled"
	}
}

func isUpcoming(e dto.ExamResponse, now string) bool {
	if e.Status != "planned" {
		return false
	}
	switch e.Admission {
	case "scheduled", "awaiting_admission", "admitted":
		return e.Date+" "+e.StartTime >= now
	}
	return false
}

// toRFC3339: "2026-12-13 18:30:00" (так SQLite хранит CURRENT_TIMESTAMP, это UTC) → "2026-12-13T18:30:00Z".
func toRFC3339(s string) *string {
	if s == "" {
		return nil
	}
	if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
		out := t.UTC().Format(time.RFC3339)
		return &out
	}
	return &s
}
