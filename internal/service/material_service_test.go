package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"autoschool/internal/apperror"
	"autoschool/internal/database"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/internal/service"
	"autoschool/migrations"
)

func newMaterialTestService(t *testing.T) (service.IMaterialService, *sql.DB, service.Actor, int64) {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(db, migrations.FS); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`INSERT INTO employees (last_name, first_name, position) VALUES ('Смирнов', 'Алексей', 'instructor')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('i@test.ru', 'x', 'instructor', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO vehicles (employee_id, brand, model, plate) VALUES (1, 'Hyundai', 'Solaris', 'А123ВС799')`); err != nil {
		t.Fatal(err)
	}

	svc := service.NewMaterialService(repository.NewMaterialRepo(db), repository.NewUserRepo(db))
	return svc, db, service.Actor{UserID: 1, Role: model.RoleInstructor}, 1
}

func TestMaterialUsageTransactionAndReport(t *testing.T) {
	svc, db, actor, vehicleID := newMaterialTestService(t)
	ctx := context.Background()
	admin := service.Actor{Role: model.RoleAdmin}
	today := time.Now().Format("2006-01-02")

	m, err := svc.CreateMaterial(ctx, admin, dto.MaterialRequest{
		Name: "Масло моторное", Unit: "л", Stock: 10, MinStock: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if m.ID <= 0 || m.LowStock {
		t.Fatalf("неверный материал: %+v", m)
	}

	for i := 0; i < 2; i++ {
		u, err := svc.CreateUsage(ctx, actor, dto.MaterialUsageRequest{
			MaterialID: m.ID, VehicleID: &vehicleID, Amount: 4, UsedAt: today,
		})
		if err != nil {
			t.Fatal(err)
		}
		if u.EmployeeName == nil || u.VehiclePlate == nil || u.MaterialName == "" {
			t.Fatalf("в ответе нет связанных имён: %+v", u)
		}
	}

	// Третье списание не проходит: 2 литра осталось, транзакция откатывается.
	_, err = svc.CreateUsage(ctx, actor, dto.MaterialUsageRequest{
		MaterialID: m.ID, VehicleID: &vehicleID, Amount: 3,
	})
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Code != "VALIDATION_ERROR" {
		t.Fatalf("ожидалась ошибка валидации, получено %v", err)
	}

	got, err := svc.GetMaterial(ctx, admin, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stock != 2 || !got.LowStock || got.UsedTotal != 8 {
		t.Fatalf("остаток/расход после отката: %+v", got)
	}
	var usages int
	if err := db.QueryRow(`SELECT COUNT(*) FROM material_usage`).Scan(&usages); err != nil || usages != 2 {
		t.Fatalf("в журнале должно быть 2 записи, получено %d (%v)", usages, err)
	}

	// Инструктор видит только свои записи; отчёт считает Opening = Ending + Used.
	list, err := svc.ListUsage(ctx, actor, dto.MaterialUsageQuery{From: today, To: today})
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 2 || list.Items[0].EmployeeID == nil {
		t.Fatalf("журнал инструктора: %+v", list)
	}
	report, err := svc.Report(ctx, service.Actor{Role: model.RoleMechanic}, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Items) != 1 || report.TotalUsed != 8 || report.Items[0].OpeningBalance != 10 ||
		report.Items[0].EndingBalance != 2 || report.Items[0].Used != 8 {
		t.Fatalf("отчёт: %+v", report)
	}

	// Инструктор без автомобиля получает ошибку.
	_, err = svc.CreateUsage(ctx, actor, dto.MaterialUsageRequest{MaterialID: m.ID, Amount: 1})
	if err == nil {
		t.Fatal("инструктор должен указать автомобиль")
	}
}

func TestVehicleUtilization(t *testing.T) {
	svc, db, _, _ := newMaterialTestService(t)
	ctx := context.Background()
	today := time.Now().Format("2006-01-02")

	if _, err := db.Exec(`INSERT INTO students (last_name, first_name) VALUES ('Иванов', 'Иван')`); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`INSERT INTO practice_lessons
		(student_id, instructor_id, vehicle_id, topic, lesson_date, start_time, end_time, hours, status)
		VALUES (1, 1, 1, 'Вождение', ?, '10:00', '12:00', 2, 'done')`, today)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO attendance (student_id, practice_lesson_id, status) VALUES (1, 1, 'present')`); err != nil {
		t.Fatal(err)
	}

	res, err := svc.VehicleUtilization(ctx, service.Actor{Role: model.RoleAdmin}, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("ожидался 1 автомобиль, получено %d", len(res.Items))
	}
	item := res.Items[0]
	// 2 часа / (1 день × 8 часов) × 100 = 25
	if item.LessonsCount != 1 || item.PlannedHours != 2 || item.DoneHours != 2 ||
		item.UsagePercent != 25 || !item.Available || item.InstructorName == nil {
		t.Fatalf("загрузка: %+v", item)
	}

	_, err = svc.VehicleUtilization(ctx, service.Actor{Role: model.RoleAdmin}, "", "")
	if err != nil {
		t.Fatal(err)
	}
}
