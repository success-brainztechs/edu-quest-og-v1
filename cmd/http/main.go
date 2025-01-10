package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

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

	router := gin.Default()
	router.Use(cors.Default())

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

	router.POST("/role", roleHandler.Role)

	router.POST("/register", userHandler.RegisterUser)

	router.POST("/auth/login", authHandler.Login)

	// Start the server
	port := os.Getenv("HTTP_PORT")

	fmt.Printf("Starting server on %s:%s...\n", os.Getenv("HTTP_URL"), port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}

}
