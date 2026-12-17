package service_test

import (
	"context"
	"errors"
	"testing"

	"autoschool/internal/apperror"
	"autoschool/internal/database"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/internal/service"
	"autoschool/migrations"
)

func hasCode(err error, code string) bool {
	var appErr *apperror.Error
	return errors.As(err, &appErr) && appErr.Code == code
}

type gradingFixture struct {
	svc       service.IGradingStaffService
	admin     service.Actor
	teacher   service.Actor
	groupID   int64
	studentID int64
	lessonID  int64
}

func newGradingFixture(t *testing.T) gradingFixture {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(db, migrations.FS); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := db.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}

	teacherID := exec(`INSERT INTO employees (last_name, first_name, position) VALUES ('Иванова','Ирина','teacher')`)
	groupID := exec(`INSERT INTO groups (name, category, start_date, teacher_id) VALUES ('24-В','B','2026-09-01',?)`, teacherID)
	studentID := exec(`INSERT INTO students (last_name, first_name, group_id) VALUES ('Смирнов','Алексей',?)`, groupID)
	exec(`INSERT INTO users (email, password_hash, role, status) VALUES ('admin@test.ru','x','admin','active')`)
	exec(`INSERT INTO users (email, password_hash, role, status, employee_id) VALUES ('teacher@test.ru','x','teacher','active',?)`, teacherID)
	lessonID := exec(`INSERT INTO theory_lessons
		(group_id, teacher_id, topic, lesson_date, start_time, end_time, status)
		VALUES (?, ?, 'ПДД', '2026-12-10', '18:30', '20:00', 'done')`, groupID, teacherID)

	svc := service.NewGradingStaffService(
		repository.NewGradingRepo(db), repository.NewTrainingRepo(db),
		repository.NewStudentRepo(db), repository.NewUserRepo(db),
	)
	return gradingFixture{
		svc: svc, admin: service.Actor{UserID: 1, Role: model.RoleAdmin},
		teacher: service.Actor{UserID: 2, Role: model.RoleTeacher},
		groupID: groupID, studentID: studentID, lessonID: lessonID,
	}
}

func TestAttendanceWriteAndRead(t *testing.T) {
	f := newGradingFixture(t)
	ctx := context.Background()

	res, err := f.svc.SaveAttendance(ctx, f.teacher, "theory", f.lessonID, dto.AttendanceRequest{
		Items: []dto.AttendanceMark{{StudentID: f.studentID, Status: "present"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].Status != "present" {
		t.Fatalf("посещаемость не сохранена: %+v", res.Items)
	}

	// повторная отметка обновляет строку, а не дублирует
	if _, err := f.svc.SaveAttendance(ctx, f.teacher, "theory", f.lessonID, dto.AttendanceRequest{
		Items: []dto.AttendanceMark{{StudentID: f.studentID, Status: "absent_excused", Reason: "Справка"}},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.Attendance(ctx, f.admin, "theory", f.lessonID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Status != "absent_excused" || got.Items[0].Reason == nil {
		t.Fatalf("неверное обновление отметки: %+v", got.Items)
	}

	// инструктор не может ставить отметки на лекции
	_, err = f.svc.SaveAttendance(ctx, service.Actor{UserID: 2, Role: model.RoleInstructor}, "theory", f.lessonID, dto.AttendanceRequest{
		Items: []dto.AttendanceMark{{StudentID: f.studentID, Status: "present"}},
	})
	if !hasCode(err, "FORBIDDEN") {
		t.Fatalf("ожидался FORBIDDEN, получено %v", err)
	}
}

func TestResultsAndExamRetakes(t *testing.T) {
	f := newGradingFixture(t)
	ctx := context.Background()

	created, err := f.svc.CreateResult(ctx, f.teacher, dto.ResultRequest{
		StudentID: f.studentID, Kind: "theory", LessonID: f.lessonID,
		Date: "2026-12-10", Title: "Контрольный тест", Outcome: "passed", Grade: "20 из 20",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.LessonID == nil || *created.LessonID != f.lessonID {
		t.Fatalf("результат не привязан к занятию: %+v", created)
	}
	list, err := f.svc.Results(ctx, f.teacher, dto.ResultListQuery{StudentID: f.studentID})
	if err != nil || list.Total != 1 {
		t.Fatalf("результаты не видны: %+v, %v", list, err)
	}

	exam, err := f.svc.CreateExam(ctx, f.admin, dto.ExamRequest{
		GroupID: f.groupID, Kind: "internal_theory", Title: "Внутренний экзамен",
		ShortTitle: "Теория", Date: "2026-12-20", StartTime: "10:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateExam(ctx, f.teacher, dto.ExamRequest{
		GroupID: f.groupID, Kind: "internal_theory", Title: "Чужой", ShortTitle: "Теория",
		Date: "2026-12-21", StartTime: "10:00",
	}); !hasCode(err, "FORBIDDEN") {
		t.Fatalf("преподаватель не должен создавать экзамены: %v", err)
	}

	record := func(outcome string, want int) {
		t.Helper()
		r, err := f.svc.RecordExamResult(ctx, f.teacher, exam.ID, dto.ExamResultRequest{
			StudentID: f.studentID, Outcome: outcome, Score: "19 из 20",
		})
		if err != nil {
			t.Fatal(err)
		}
		if r.AttemptNo != want {
			t.Fatalf("attemptNo = %d, хочется %d", r.AttemptNo, want)
		}
	}
	record("failed", 1)
	record("failed", 2) // пересдача
	record("passed", 3)

	_, err = f.svc.RecordExamResult(ctx, f.teacher, exam.ID, dto.ExamResultRequest{
		StudentID: f.studentID, Outcome: "failed",
	})
	if !hasCode(err, "ALREADY_PASSED") {
		t.Fatalf("ожидался ALREADY_PASSED, получено %v", err)
	}

	detail, err := f.svc.Exam(ctx, f.teacher, exam.ID)
	if err != nil || len(detail.Results) != 3 {
		t.Fatalf("итоги экзамена не видны: %+v, %v", detail, err)
	}
	if detail.Exam.Status != "done" {
		t.Fatalf("экзамен должен стать проведённым, статус %q", detail.Exam.Status)
	}
}
