package main

import (
	"log"
	"net/http"
	"time"

	"autoschool/internal/config"
	"autoschool/internal/database"
	"autoschool/internal/handler"
	"autoschool/internal/repository"
	"autoschool/internal/server"
	"autoschool/internal/service"
	"autoschool/migrations"
	"autoschool/pkg/jwtutil"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("не удалось открыть базу: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db, migrations.FS); err != nil {
		log.Fatalf("ошибка миграций: %v", err)
	}

	// Сборка слоёв снизу вверх: DAL → BLL → контроллеры
	jwtManager := jwtutil.NewManager(cfg.JWTSecret)

	userRepo := repository.NewUserRepo(db)
	studentRepo := repository.NewStudentRepo(db)
	trainingRepo := repository.NewTrainingRepo(db)

	vehicleRepo := repository.NewVehicleRepo(db)
	authSvc := service.NewAuthService(userRepo, jwtManager)
	enrollmentSvc := service.NewEnrollmentService(studentRepo, trainingRepo, userRepo)
	scheduleSvc := service.NewScheduleService(studentRepo, trainingRepo, userRepo, vehicleRepo)
	gradingSvc := service.NewGradingService(studentRepo, trainingRepo)

	authHandler := handler.NewAuthHandler(authSvc)
	studentHandler := handler.NewStudentHandler(enrollmentSvc)
	trainingHandler := handler.NewTrainingHandler(scheduleSvc, gradingSvc, enrollmentSvc)

	staffSvc := service.NewStaffService(userRepo)
	staffHandler := handler.NewStaffHandler(staffSvc)

	fleetSvc := service.NewFleetService(vehicleRepo, userRepo)
	vehicleHandler := handler.NewVehicleHandler(fleetSvc)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.NewRouter(authHandler, studentHandler, trainingHandler, staffHandler, vehicleHandler, jwtManager),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	log.Printf("сервер запущен на http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
