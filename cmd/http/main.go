package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	auth "main.go/internal/adapter/auth/jwt"
	"main.go/internal/adapter/config"
	"main.go/internal/adapter/handler/http"
	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/adapter/storage/postgres/repository"
	"main.go/internal/core/service"
)

func main() {

	// Load environment variables
	config, err := config.New()
	if err != nil {
		slog.Error("Error loading environment variables", "error", err)
		os.Exit(1)
	}

	slog.Info("Starting the application", "app", config.App.Name, "env", config.App.Env)

	// Init database
	ctx := context.Background()
	db, err := postgres.New(ctx, config.DB)
	if err != nil {
		slog.Error("Error initializing database connection", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	slog.Info("Successfully connected to the database", "db", config.DB.Connection)

	token, err := auth.New(config.Token)
	if err != nil {
		slog.Error("Error initializing token service", "error", err)
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := http.NewUserHandler(userService)

	authService := service.NewAuthService(userRepo, token)
	authHandler := http.NewAuthHandler(authService)

	roleRepo := repository.NewRoleRepository(db)
	roleService := service.NewRoleService(roleRepo)
	roleHandler := http.NewRoleHandler(roleService)

	EnrollmentLessonRepo := repository.NewEnrollmentLessonRepository(db)

	EnrollmentRepo := repository.NewEnrollmentRepository(db)
	EnrollmentService := service.NewEnrollmentService(EnrollmentRepo, EnrollmentLessonRepo)
	EnrollmentHandler := http.NewEnrollmentHandler(EnrollmentService)

	courseRepo := repository.NewCourseRepository(db)
	courseService := service.NewCourseService(courseRepo, EnrollmentService)
	courseHander := http.NewCourseHandler(courseService)

	chapterRepo := repository.NewChapterRepository(db)
	chapterService := service.NewChapterService(chapterRepo, courseRepo)
	chapterHandler := http.NewChapterHandler(chapterService)

	LessonRepo := repository.NewLessonRepository(db)
	LessonService := service.NewLessonService(LessonRepo)
	LessonHandler := http.NewLessonHandler(LessonService)

	ProgressRepo := repository.NewProgressTrackingRepository(db)
	ProgressService := service.NewProgressTrackingService(ProgressRepo, EnrollmentService, LessonService)
	ProgressHandler := http.NewProgressTrackinghandler(ProgressService)

	// // Create the job channel to serve as an adapter port.
	// jobChan := make(chan domain.Job, 10) // Buffered channel for demo purposes.

	// // Instantiate the domain service with the job channel.
	// jobService := service.NewJobService(jobChan)

	// // Create a concrete job processor adapter.
	// processor := worker.NewConsoleJobProcessor()

	// // Start the background job worker.
	// worker.StartJobWorker(jobChan, processor)

	// // Simulate the application triggering background jobs with event names.
	// events := []struct {
	// 	eventName string
	// 	payload   string
	// }{
	// 	{"check-mark-as-completed", "Order #12345"},
	// 	{"check-mark-as-completed", "Task #67890"},
	// 	{"other-event", "Data for unhandled event"},
	// }

	// for _, evt := range events {
	// 	fmt.Printf("Main: Creating job with event '%s' and payload: %s\n", evt.eventName, evt.payload)
	// 	jobService.CreateJob(evt.eventName, evt.payload)
	// 	time.Sleep(500 * time.Millisecond)
	// }

	// // Give the worker some time to process before exiting.
	// time.Sleep(3 * time.Second)
	// close(jobChan)

	router, err := http.NewRouter(config.HTTP, token, *userHandler, *roleHandler, *authHandler, *courseHander, *chapterHandler, *LessonHandler, *EnrollmentHandler, *ProgressHandler)
	if err != nil {
		fmt.Println(err)

	}

	// Start the server
	port := os.Getenv("HTTP_PORT")

	fmt.Printf("Starting server on %s:%s...\n", os.Getenv("HTTP_URL"), port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}

}
