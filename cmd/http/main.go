package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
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

	// // Set logger
	// logger.Set(config.App)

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

	router := gin.Default()
	router.Use(cors.Default())

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := http.NewUserHandler(userService)

	roleRepo := repository.NewRoleRepository(db)
	roleService := service.NewRoleService(roleRepo)
	roleHandler := http.NewRoleHandler(roleService)

	loginRepo := repository.NewLoginrepository(db)
	loginServince := service.NewLoginSercive(loginRepo)
	LoginHandler := http.NewLoginHandler(loginServince)
	//Setup routes

	router.POST("/role", roleHandler.Role)

	router.POST("/register", userHandler.RegisterUser)

	router.POST("/login", LoginHandler.LoginUser)

	// Start the server
	port := os.Getenv("HTTP_PORT")

	fmt.Printf("Starting server on %s:%s...\n", os.Getenv("HTTP_URL"), port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}

}
