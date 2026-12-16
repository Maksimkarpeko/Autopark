package server

import (
	"net/http"

	"autoschool/internal/handler"
	"autoschool/internal/middleware"
	"autoschool/internal/model"
	"autoschool/pkg/jwtutil"
	"autoschool/pkg/response"
)

func NewRouter(authH *handler.AuthHandler, studentH *handler.StudentHandler,
	trainingH *handler.TrainingHandler, staffH *handler.StaffHandler,
	vehicleH *handler.VehicleHandler, jwt *jwtutil.Manager) http.Handler {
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

	mux.Handle("GET /api/v1/employees", staffOnly(staffH.List))
	mux.Handle("GET /api/v1/employees/structure", staffOnly(staffH.Structure))
	mux.Handle("POST /api/v1/employees", staffOnly(staffH.Create))
	mux.Handle("GET /api/v1/employees/{id}", staffOnly(staffH.Get))
	mux.Handle("PUT /api/v1/employees/{id}", staffOnly(staffH.Update))
	mux.Handle("PUT /api/v1/employees/{id}/assignment", staffOnly(staffH.ChangeAssignment))
	mux.Handle("POST /api/v1/employees/{id}/account", staffOnly(staffH.CreateAccount))
	mux.Handle("DELETE /api/v1/employees/{id}", staffOnly(staffH.Delete))

	return middleware.Chain(mux, middleware.Logger, middleware.CORS)
}
