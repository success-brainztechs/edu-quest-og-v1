package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	auth "github.com/brainztechs/edu-quest/internal/adapter/auth/jwt"
	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/adapter/handler/http"
	"github.com/brainztechs/edu-quest/internal/adapter/logger"

	"github.com/brainztechs/edu-quest/internal/adapter/notify/resend"
	"github.com/brainztechs/edu-quest/internal/adapter/notify/sms"
	"github.com/brainztechs/edu-quest/internal/adapter/notify/smtp"
	"github.com/brainztechs/edu-quest/internal/adapter/payment/esewa"
	"github.com/brainztechs/edu-quest/internal/adapter/payment/khalti"
	awsRepository "github.com/brainztechs/edu-quest/internal/adapter/storage/aws"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres/repository"

	"github.com/brainztechs/edu-quest/internal/adapter/worker"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/service"
)

func main() {
	// Load environment variables
	config, err := config.New()
	if err != nil {
		slog.Error("Error loading environment variables", "error", err)
		os.Exit(1)
	}

	logger.Set(config.App)
	ctx := context.Background()
	slog.Info("Starting the application", "app", config.App.Name, "env", config.App.Env)

	// Init database
	db, err := postgres.New(ctx, config.DB)
	if err != nil {
		slog.Error("Error initializing database connection", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	slog.Info("Successfully connected to the database", "db", config.DB.Connection)

	// enable auto-migrations for development
	if config.App.Env == "development" {
		// Run migrations
		if err := db.Migrate(); err != nil {
			log.Fatalf("Failed to apply migrations: %v", err)
		}

		// Run seeds
		if err := db.Seed(); err != nil {
			log.Fatalf("Failed to apply seeds: %v", err)
		}

		slog.Info("Successfully migrated the database")
	}

	token, err := auth.New(config.Token, repository.NewRefreshTokenRepository(db))
	if err != nil {
		slog.Error("Error initializing token service", "error", err)
		os.Exit(1)
	}
	var emailSender port.NotificationSender

	if config.Resend.ApiKey != "" {
		emailSender = resend.NewResend(config.Resend)
	} else if config.SMTP.Enabled {
		emailSender = smtp.NewSMTP(config.SMTP)
	}
	NotificationRepo := repository.NewNotificationRepository(db)
	smsNotifier := sms.NewSMSSender(config.SMS)

	// Register senders
	senders := map[string]port.NotificationSender{
		"email": emailSender,
		"sms":   smsNotifier,
	}
	NotificationService := service.NewNotificationService(NotificationRepo, senders)
	seedRepo := repository.NewSeedRepository(db)
	seedService := service.NewSeedService(seedRepo)
	seedHandler := http.NewSeedHandler(seedService)

	helpAndSupportRepo := repository.NewHelpSupportRepository(db)
	helpAndSupportService := service.NewHelpSupportService(helpAndSupportRepo, NotificationService)
	helpAndSupportHandler := http.NewHelpSupprtHandler(helpAndSupportService)

	//audit Repo
	auditRepo := repository.NewAuditRepository(db)
	auditService := service.NewAuditService(auditRepo)

	// Create the job channel to serve as an adapter port.
	jobChan := make(chan domain.Job, 10) // Buffered channel for demo purposes.

	// Instantiate the domain service with the job channel.
	jobService := service.NewJobService(jobChan)

	awsRepo := awsRepository.NewAwsRepository(config.AWS)
	awsService := service.NewAwsService(awsRepo)
	awsHandler := http.NewAwsHandler(awsService)

	courseRepo := repository.NewCourseRepository(db)
	loginTrackingRepo := repository.NewLoginTrackingRepository(db)
	loginTrackingService := service.NewLoginTrackingService(loginTrackingRepo)

	userRepo := repository.NewUserRepository(db)
	emailService := service.NewEmailService()

	paymentRepo := repository.NewPaymentRepository(db)
	paymentService := service.NewPaymentService(paymentRepo, userRepo)
	paymentHandler := http.NewPaymentHandler(paymentService)

	ratingRepository := repository.NewRatingsRepository(db)

	profileProgressTrackingRepository := repository.NewProfileProgressTrackingRepository(db)
	profileProgressTrackingService := service.NewProfileProgressTrackingService(profileProgressTrackingRepository, userRepo, NotificationService)

	userService := service.NewUserService(userRepo, emailService, jobService, courseRepo, awsService, paymentService, profileProgressTrackingService, NotificationService, ratingRepository)

	authService := service.NewAuthService(userRepo, token, loginTrackingService)

	seesionRepo := repository.NewSessionRepository(db)
	sessionService := service.NewSessionService(seesionRepo, userService, awsService, paymentService, NotificationService, ratingRepository)
	sessionHandler := http.NewSessionHandler(sessionService, userService)

	authHandler := http.NewAuthHandler(authService, loginTrackingService)

	profileProgressHandler := http.NewProfileProgressTrackinghandler(profileProgressTrackingService)

	roleRepo := repository.NewRoleRepository(db)
	roleService := service.NewRoleService(roleRepo)
	roleHandler := http.NewRoleHandler(roleService)

	EnrollmentLessonRepo := repository.NewEnrollmentLessonRepository(db)

	EnrollmentRepo := repository.NewEnrollmentRepository(db)

	LessonRepo := repository.NewLessonRepository(db)
	QuizRepo := repository.NewQuizRepository(db)
	ProgressRepo := repository.NewProgressTrackingRepository(db)
	EnrollmentService := service.NewEnrollmentService(userService, courseRepo, EnrollmentRepo, EnrollmentLessonRepo, LessonRepo, emailService, ProgressRepo, paymentService, NotificationService, awsService)
	EnrollmentHandler := http.NewEnrollmentHandler(EnrollmentService)
	chapterRepo := repository.NewChapterRepository(db)
	courseService := service.NewCourseService(courseRepo, EnrollmentService, awsService, ratingRepository, chapterRepo, LessonRepo, QuizRepo, auditService, NotificationService)
	userHandler := http.NewUserHandler(userService, authService, awsService, NotificationService, paymentService, sessionService, courseService)
	courseHander := http.NewCourseHandler(courseService)

	LessonService := service.NewLessonService(LessonRepo, courseRepo, awsService, auditService)
	LessonHandler := http.NewLessonHandler(LessonService, courseService)
	muxService := service.NewMuxService(LessonService, courseService, userService)
	muxHandler := http.NewmuxHandler(muxService)

	ratingService := service.NewRatingsService(ratingRepository, courseService, NotificationService, sessionService, userService)
	ratingHandler := http.NewRatingHandler(ratingService, jobService)

	chapterService := service.NewChapterService(chapterRepo, courseRepo, auditService)
	chapterHandler := http.NewChapterHandler(chapterService, courseService)

	QuizService := service.NewQuizService(QuizRepo, LessonRepo)
	QuizHandler := http.NewQuizHandler(QuizService, courseService)

	ProgressService := service.NewProgressTrackingService(ProgressRepo, EnrollmentService, LessonService, jobService, ratingService, emailService, userService, NotificationService, courseService)
	ProgressHandler := http.NewProgressTrackinghandler(ProgressService)

	NotesRepo := repository.NewNotesRepository(db)
	NoteService := service.NewNoteService(NotesRepo)
	NotesHandler := http.NewNotesHandler(NoteService)

	processor := worker.NewConsoleJobProcessor(ProgressService, userService, emailService, courseService, NotificationService)
	khaltiClient := khalti.NewKhaltiClient()
	KhaltipaymentService := service.NewKhaltiPaymentService(khaltiClient)
	KhaltipaymentHandler := http.NewKhaltiPaymentHandler(KhaltipaymentService)

	EsewaClient := esewa.NewEsewaClient()
	EsewaPaymentService := service.NewEsewaPaymentService(EsewaClient)
	EsewaPaymentHandler := http.NewEsewaPaymentHandler(EsewaPaymentService)

	// Start the background job worker.
	worker.StartJobWorker(jobChan, processor)
	worker.StarUnverifiedProfileCronJobs(jobChan)

	router, err := http.NewRouter(config.HTTP, token, *userHandler, *roleHandler, *authHandler, *courseHander, *chapterHandler, *LessonHandler, *EnrollmentHandler, *ProgressHandler, *QuizHandler, *NotesHandler, *ratingHandler, *seedHandler, *sessionHandler, *muxHandler, *awsHandler, *profileProgressHandler, *paymentHandler, *helpAndSupportHandler, *KhaltipaymentHandler, *EsewaPaymentHandler)
	if err != nil {
		fmt.Println(err)

	}
	bootstrap(ctx, seedService)

	// Start the server
	port := os.Getenv("HTTP_PORT")

	fmt.Printf("Starting server on %s:%s...\n", os.Getenv("HTTP_URL"), port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}

}

// bootstrap initializes the system with default data or configurations.

func bootstrap(ctx context.Context, seedService port.SeedService) {

	if err := seedService.SeedCategoryFromCSV(ctx, "categories.csv"); err != nil {
		slog.Error("Error during bootstrap", "error", err)
		os.Exit(1)
	}
	if err := seedService.SeedLanguageFromCSV(ctx, "languages.csv"); err != nil {
		slog.Error("Error during bootstrap", "error", err)
		os.Exit(1)
	}
	if err := seedService.SeedRoleTableFromCSV(ctx, "roles.csv"); err != nil {
		slog.Error("Error during bootstrap", "error", err)
		os.Exit(1)
	}
	if err := seedService.SeedCountriesFromCSV(ctx, "countries_name.csv"); err != nil {
		slog.Error("Error during bootstrap", "error", err)
		os.Exit(1)
	}

	slog.Info("Bootstrap completed successfully")
}
