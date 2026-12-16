package service

import (
	"context"
	"math"
	"strings"
	"time"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

const nowLayout = "2006-01-02 15:04"

type IScheduleService interface {
	// для учащегося
	Summary(ctx context.Context, userID int64) (*dto.ScheduleSummary, error)
	List(ctx context.Context, userID int64, tab, lessonType string) (*dto.ScheduleResponse, error)
	Lesson(ctx context.Context, userID int64, kind string, id int64) (*dto.LessonResponse, error)

	// для сотрудников (администратор, преподаватель, инструктор)
	ListLessons(ctx context.Context, actor Actor, q dto.LessonListQuery) (*dto.LessonListResponse, error)
	StaffLesson(ctx context.Context, actor Actor, kind string, id int64) (*dto.StaffLessonResponse, error)
	CreateLesson(ctx context.Context, actor Actor, kind string, req dto.LessonRequest) (*dto.StaffLessonResponse, error)
	UpdateLesson(ctx context.Context, actor Actor, kind string, id int64, req dto.LessonRequest) (*dto.StaffLessonResponse, error)
	RescheduleLesson(ctx context.Context, actor Actor, kind string, id int64, req dto.RescheduleRequest) (*dto.StaffLessonResponse, error)
	CancelLesson(ctx context.Context, actor Actor, kind string, id int64) (*dto.StaffLessonResponse, error)
	Workload(ctx context.Context, actor Actor, from, to string) (*dto.WorkloadResponse, error)
}

type scheduleService struct {
	students repository.IStudentRepo
	lessons  repository.ITrainingRepo
	users    repository.IUserRepo
	vehicles repository.IVehicleRepo
}

func NewScheduleService(students repository.IStudentRepo, lessons repository.ITrainingRepo,
	users repository.IUserRepo, vehicles repository.IVehicleRepo) IScheduleService {
	return &scheduleService{students: students, lessons: lessons, users: users, vehicles: vehicles}
}

func (s *scheduleService) Summary(ctx context.Context, userID int64) (*dto.ScheduleSummary, error) {
	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	st, err := s.students.GetHoursStats(ctx, sid)
	if err != nil {
		return nil, err
	}
	next, err := s.lessons.FindLessons(ctx, sid, repository.LessonFilter{
		When: "upcoming", Status: "planned", Now: time.Now().Format(nowLayout), Limit: 1,
	})
	if err != nil {
		return nil, err
	}

	conducted := st.DoneTheory + st.DonePractice
	hoursDone := st.TheoryHours + st.DrivingHours
	hoursTotal := st.TheoryTotal + st.DrivingTotal

	sum := &dto.ScheduleSummary{
		Conducted: dto.ConductedStat{Lessons: conducted, Theory: st.DoneTheory, Practice: st.DonePractice},
		Course:    dto.CourseProgress{HoursDone: hoursDone, HoursTotal: hoursTotal, Percent: percentOf(hoursDone, hoursTotal)},
		Attended:  dto.AttendedStat{Lessons: st.Attended},
		Missed:    dto.MissedStat{Lessons: st.Missed},
	}
	if conducted > 0 {
		// 65 из 66 → 98.5 (одна цифра после запятой)
		sum.Attended.Percent = math.Round(float64(st.Attended)*1000/float64(conducted)) / 10
	}
	if st.LastMiss != nil {
		excused := st.LastMiss.Excused
		sum.Missed.LastExcused = &excused
		sum.Missed.LastReason = st.LastMiss.Reason
	}
	if len(next) > 0 {
		l := toLesson(next[0])
		sum.NextLesson = &l
	}
	return sum, nil
}

func (s *scheduleService) List(ctx context.Context, userID int64, tab, lessonType string) (*dto.ScheduleResponse, error) {
	if tab == "" {
		tab = "upcoming"
	}
	if lessonType == "" {
		lessonType = "all"
	}
	if tab != "upcoming" && tab != "past" && tab != "all" {
		return nil, apperror.Validation("Параметр tab: upcoming, past или all")
	}
	if lessonType != "all" && lessonType != "theory" && lessonType != "practice" {
		return nil, apperror.Validation("Параметр type: all, theory или practice")
	}

	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}

	f := repository.LessonFilter{Now: time.Now().Format(nowLayout)}
	if tab != "all" {
		f.When = tab
	}
	if lessonType != "all" {
		f.Kind = lessonType
	}
	rows, err := s.lessons.FindLessons(ctx, sid, f)
	if err != nil {
		return nil, err
	}

	// Список уже отсортирован по дате, поэтому группируем «на лету»:
	// пока дата та же — кладём в последний день, иначе начинаем новый.
	days := make([]dto.ScheduleDay, 0)
	for _, row := range rows {
		l := toLesson(row)
		if n := len(days); n > 0 && days[n-1].Date == l.Date {
			days[n-1].Lessons = append(days[n-1].Lessons, l)
		} else {
			days = append(days, dto.ScheduleDay{Date: l.Date, Lessons: []dto.LessonResponse{l}})
		}
	}
	return &dto.ScheduleResponse{Tab: tab, Type: lessonType, Days: days}, nil
}

func (s *scheduleService) Lesson(ctx context.Context, userID int64, kind string, id int64) (*dto.LessonResponse, error) {
	if kind != "theory" && kind != "practice" {
		return nil, apperror.Validation("Тип занятия: theory или practice")
	}
	sid, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.lessons.FindLessons(ctx, sid, repository.LessonFilter{Kind: kind, ID: id, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperror.ErrNotFound // нет такого или оно чужое — ответ одинаковый
	}
	l := toLesson(rows[0])
	return &l, nil
}

func toLesson(r model.LessonRow) dto.LessonResponse {
	l := dto.LessonResponse{
		ID: r.ID, Kind: r.Kind, Date: r.Date,
		StartTime: r.StartTime, EndTime: r.EndTime,
		DurationMinutes: minutesBetween(r.StartTime, r.EndTime),
		Hours:           r.Hours,
		Topic:           r.Topic, Description: r.Description,
		Status: r.Status, Attendance: r.Attendance,
		Place: dto.LessonPlace{Name: r.PlaceName, Address: r.PlaceAddress},
	}
	if r.PersonLast != nil {
		l.Staff = &dto.LessonStaff{
			Name:      fullName(*r.PersonLast, deref(r.PersonFirst), r.PersonMiddle),
			ShortName: shortName(*r.PersonLast, deref(r.PersonFirst), r.PersonMiddle),
		}
	}
	if r.VehiclePlate != nil {
		l.Vehicle = &dto.LessonVehicle{
			Model: strings.TrimSpace(deref(r.VehicleBrand) + " " + deref(r.VehicleModel)),
			Plate: *r.VehiclePlate,
		}
	}
	return l
}

func minutesBetween(start, end string) int {
	s, err1 := time.Parse("15:04", start)
	e, err2 := time.Parse("15:04", end)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(e.Sub(s).Minutes())
}

func percentOf(done, total int) int {
	if total <= 0 {
		return 0
	}
	return min(int(math.Round(float64(done)*100/float64(total))), 100)
}
