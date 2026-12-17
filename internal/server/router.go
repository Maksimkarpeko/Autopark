package server

import (
	"net/http"

	"autoschool/docs/swagger"
	"autoschool/internal/handler"
	"autoschool/internal/middleware"
	"autoschool/internal/model"
	"autoschool/pkg/jwtutil"
	"autoschool/pkg/response"
)

func NewRouter(authH *handler.AuthHandler, studentH *handler.StudentHandler,
	trainingH *handler.TrainingHandler, staffH *handler.StaffHandler,
	vehicleH *handler.VehicleHandler, gradingH *handler.GradingHandler,
	notificationH *handler.NotificationHandler, auditH *handler.AuditHandler,
	materialH *handler.MaterialHandler, jwt *jwtutil.Manager,
	auditMW func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()

	auth := middleware.Auth(jwt)                             // только с токеном
	onlyStudent := middleware.RequireRole(model.RoleStudent) // и только роль «учащийся»

	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Авторизация
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.Handle("GET /api/v1/auth/me", auth(http.HandlerFunc(authH.Me)))
	mux.Handle("POST /api/v1/auth/logout", auth(http.HandlerFunc(authH.Logout)))

	// Личный кабинет учащегося: нужен токен И роль student
	student := func(h http.HandlerFunc) http.Handler { return auth(onlyStudent(h)) }

	mux.Handle("GET /api/v1/students/me/profile", student(studentH.Profile))
	mux.Handle("PUT /api/v1/students/me", student(studentH.UpdateMe))
	mux.Handle("GET /api/v1/students/me/documents", student(studentH.Documents))

	// Расписание, экзамены, результаты (TrainingController)
	mux.Handle("GET /api/v1/students/me/schedule/summary", student(trainingH.ScheduleSummary))
	mux.Handle("GET /api/v1/students/me/schedule", student(trainingH.Schedule))
	mux.Handle("GET /api/v1/students/me/lessons/{kind}/{id}", student(trainingH.Lesson))
	mux.Handle("GET /api/v1/students/me/exams/next", student(trainingH.NextExam))
	mux.Handle("GET /api/v1/students/me/exams", student(trainingH.Exams))
	mux.Handle("GET /api/v1/students/me/results", student(trainingH.Results))

	adminOnly := func(h http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(model.RoleAdmin)(h))
	}
	adminOrTeacher := func(h http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(model.RoleAdmin, model.RoleTeacher)(h))
	}

	// Универсальная обёртка: токен + одна из перечисленных ролей
	guard := func(roles ...string) func(http.HandlerFunc) http.Handler {
		return func(h http.HandlerFunc) http.Handler { return auth(middleware.RequireRole(roles...)(h)) }
	}
	fleetRead := guard(model.RoleAdmin, model.RoleMechanic, model.RoleInstructor)
	fleetWork := guard(model.RoleAdmin, model.RoleMechanic)
	anyStaff := guard(model.RoleAdmin, model.RoleHR, model.RoleTeacher, model.RoleInstructor, model.RoleMechanic)

	// Договоры (администратор)
	mux.Handle("GET /api/v1/students/{id}/contracts", adminOnly(studentH.ContractsOf))
	mux.Handle("POST /api/v1/students/{id}/contracts", adminOnly(studentH.AddContract))
	mux.Handle("GET /api/v1/contracts/{id}", adminOnly(studentH.GetContract))
	mux.Handle("PUT /api/v1/contracts/{id}", adminOnly(studentH.EditContract))
	mux.Handle("DELETE /api/v1/contracts/{id}", adminOnly(studentH.TerminateContract))

	// Автомобили и техобслуживание (VehicleController)
	mux.Handle("GET /api/v1/vehicles", fleetRead(vehicleH.List))
	mux.Handle("GET /api/v1/vehicles/{id}", fleetRead(vehicleH.Get))
	mux.Handle("POST /api/v1/vehicles", adminOnly(vehicleH.Create))
	mux.Handle("PUT /api/v1/vehicles/{id}", adminOnly(vehicleH.Update))
	mux.Handle("PUT /api/v1/vehicles/{id}/status", fleetWork(vehicleH.SetStatus))
	mux.Handle("DELETE /api/v1/vehicles/{id}", adminOnly(vehicleH.Retire))
	mux.Handle("GET /api/v1/vehicles/{id}/maintenance", fleetRead(vehicleH.Maintenance))
	mux.Handle("POST /api/v1/vehicles/{id}/maintenance", fleetWork(vehicleH.AddMaintenance))
	mux.Handle("DELETE /api/v1/maintenance/{id}", fleetWork(vehicleH.DeleteMaintenance))

	// Учебные площадки: читают все сотрудники, меняет администратор
	mux.Handle("GET /api/v1/sites", anyStaff(vehicleH.Sites))
	mux.Handle("GET /api/v1/sites/{id}", anyStaff(vehicleH.GetSite))
	mux.Handle("POST /api/v1/sites", adminOnly(vehicleH.CreateSite))
	mux.Handle("PUT /api/v1/sites/{id}", adminOnly(vehicleH.UpdateSite))
	mux.Handle("DELETE /api/v1/sites/{id}", adminOnly(vehicleH.DeleteSite))
	// Учащиеся и документы (администратор). Маршруты /students/me/... из кабинета учащегося
	// остаются: «me» точнее, чем {id}, поэтому Go выбирает их.
	mux.Handle("GET /api/v1/students", adminOnly(studentH.List))
	mux.Handle("POST /api/v1/students", adminOnly(studentH.Create))
	mux.Handle("GET /api/v1/students/{id}", adminOnly(studentH.Get))
	mux.Handle("PUT /api/v1/students/{id}", adminOnly(studentH.Update))
	mux.Handle("PUT /api/v1/students/{id}/enrollment", adminOnly(studentH.Enroll))
	mux.Handle("POST /api/v1/students/{id}/account", adminOnly(studentH.CreateAccount))
	mux.Handle("DELETE /api/v1/students/{id}", adminOnly(studentH.Expel))
	mux.Handle("GET /api/v1/students/{id}/documents", adminOnly(studentH.DocumentsOf))
	mux.Handle("POST /api/v1/students/{id}/documents", adminOnly(studentH.AddDocument))
	mux.Handle("PUT /api/v1/documents/{id}", adminOnly(studentH.EditDocument))
	mux.Handle("DELETE /api/v1/documents/{id}", adminOnly(studentH.RemoveDocument))

	// Группы: читают администратор и преподаватель (свои), меняет только администратор
	mux.Handle("GET /api/v1/groups", adminOrTeacher(trainingH.Groups))
	mux.Handle("GET /api/v1/groups/{id}", adminOrTeacher(trainingH.GetGroup))
	mux.Handle("GET /api/v1/groups/{id}/students", adminOrTeacher(trainingH.GroupStudents))
	mux.Handle("POST /api/v1/groups", adminOnly(trainingH.CreateGroup))
	mux.Handle("PUT /api/v1/groups/{id}", adminOnly(trainingH.UpdateGroup))
	mux.Handle("DELETE /api/v1/groups/{id}", adminOnly(trainingH.DeleteGroup))
	// Кадры: только администратор и специалист по кадрам
	staffOnly := func(h http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(model.RoleAdmin, model.RoleHR)(h))
	}

	// Занятия: администратор, преподаватель (лекции), инструктор (вождение)
	lessonStaff := guard(model.RoleAdmin, model.RoleTeacher, model.RoleInstructor)

	mux.Handle("GET /api/v1/lessons", lessonStaff(trainingH.StaffLessons))
	mux.Handle("GET /api/v1/lessons/workload", lessonStaff(trainingH.Workload))
	mux.Handle("GET /api/v1/lessons/{kind}/{id}", lessonStaff(trainingH.StaffLesson))
	mux.Handle("POST /api/v1/lessons/{kind}", lessonStaff(trainingH.CreateLesson))
	mux.Handle("PUT /api/v1/lessons/{kind}/{id}", lessonStaff(trainingH.UpdateLesson))
	mux.Handle("PUT /api/v1/lessons/{kind}/{id}/reschedule", lessonStaff(trainingH.RescheduleLesson))
	mux.Handle("POST /api/v1/lessons/{kind}/{id}/cancel", lessonStaff(trainingH.CancelLesson))

	// Посещаемость: преподаватель — теория, инструктор — практика, администратор — всё
	mux.Handle("GET /api/v1/lessons/{kind}/{id}/attendance", lessonStaff(gradingH.Attendance))
	mux.Handle("PUT /api/v1/lessons/{kind}/{id}/attendance", lessonStaff(gradingH.SaveAttendance))

	// Результаты обучения: те же роли и ограничения по виду занятия
	mux.Handle("GET /api/v1/results", lessonStaff(gradingH.Results))
	mux.Handle("POST /api/v1/results", lessonStaff(gradingH.CreateResult))
	mux.Handle("PUT /api/v1/results/{id}", lessonStaff(gradingH.UpdateResult))
	mux.Handle("DELETE /api/v1/results/{id}", lessonStaff(gradingH.DeleteResult))

	// Экзамены: администратор организует, преподаватель/инструктор вносят итоги и пересдачи
	mux.Handle("GET /api/v1/exams", lessonStaff(gradingH.Exams))
	mux.Handle("POST /api/v1/exams", adminOnly(gradingH.CreateExam))
	mux.Handle("GET /api/v1/exams/{id}", lessonStaff(gradingH.Exam))
	mux.Handle("PUT /api/v1/exams/{id}", adminOnly(gradingH.UpdateExam))
	mux.Handle("DELETE /api/v1/exams/{id}", adminOnly(gradingH.CancelExam))
	mux.Handle("GET /api/v1/exams/{id}/results", lessonStaff(gradingH.ExamResults))
	mux.Handle("POST /api/v1/exams/{id}/results", lessonStaff(gradingH.RecordExamResult))
	mux.Handle("DELETE /api/v1/exam-results/{id}", adminOnly(gradingH.DeleteExamResult))

	mux.Handle("GET /api/v1/employees", staffOnly(staffH.List))
	mux.Handle("GET /api/v1/employees/structure", staffOnly(staffH.Structure))
	mux.Handle("POST /api/v1/employees", staffOnly(staffH.Create))
	mux.Handle("GET /api/v1/employees/{id}", staffOnly(staffH.Get))
	mux.Handle("PUT /api/v1/employees/{id}", staffOnly(staffH.Update))
	mux.Handle("PUT /api/v1/employees/{id}/assignment", staffOnly(staffH.ChangeAssignment))
	mux.Handle("POST /api/v1/employees/{id}/account", staffOnly(staffH.CreateAccount))
	mux.Handle("DELETE /api/v1/employees/{id}", staffOnly(staffH.Delete))

	// Уведомления: читает любой авторизованный пользователь; создают admin/hr
	mux.Handle("GET /api/v1/notifications", auth(http.HandlerFunc(notificationH.List)))
	mux.Handle("GET /api/v1/notifications/unread-count", auth(http.HandlerFunc(notificationH.UnreadCount)))
	mux.Handle("POST /api/v1/notifications/{id}/read", auth(http.HandlerFunc(notificationH.MarkRead)))
	mux.Handle("POST /api/v1/notifications/read-all", auth(http.HandlerFunc(notificationH.MarkAllRead)))
	mux.Handle("POST /api/v1/notifications", guard(model.RoleAdmin, model.RoleHR)(notificationH.Create))

	// Журнал действий: только администратор
	mux.Handle("GET /api/v1/audit-log", adminOnly(auditH.List))
	mux.Handle("GET /api/v1/audit-log/{id}", adminOnly(auditH.Get))

	// Материалы и расход: admin, instructor, mechanic (создание/редактирование — admin)
	materialsRead := guard(model.RoleAdmin, model.RoleInstructor, model.RoleMechanic)
	materialsReport := guard(model.RoleAdmin, model.RoleMechanic)
	mux.Handle("GET /api/v1/materials", materialsRead(materialH.List))
	mux.Handle("GET /api/v1/materials/report", materialsReport(materialH.Report))
	mux.Handle("GET /api/v1/materials/{id}", materialsRead(materialH.Get))
	mux.Handle("POST /api/v1/materials", adminOnly(materialH.Create))
	mux.Handle("PUT /api/v1/materials/{id}", adminOnly(materialH.Update))
	mux.Handle("GET /api/v1/material-usage", materialsRead(materialH.Usage))
	mux.Handle("POST /api/v1/material-usage", materialsRead(materialH.CreateUsage))
	mux.Handle("GET /api/v1/vehicles/utilization", materialsReport(materialH.VehicleUtilization))

	// Интерактивная документация API: /swagger/ и /swagger/openapi.yaml
	swagger.Register(mux)

	return middleware.Chain(mux, auditMW, middleware.Logger, middleware.CORS)
}
