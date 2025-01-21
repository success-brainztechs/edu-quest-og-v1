package http

import (
	"github.com/gin-gonic/gin"
	"main.go/internal/adapter/config"
	"main.go/internal/core/port"
)

// Router is a wrapper for HTTP router
type Router struct {
	*gin.Engine
}

func NewRouter(
	config *config.HTTP,
	token port.TokenService,
	userHandler UserHandler,
	roleHandler RoleHandler,
	authHandler AuthHandler,
	courseHandler CourseHandler,
) (*Router, error) {

	router := gin.Default()
	router.Use(CORSMiddleware())

	v1 := router.Group("/auth")
	{
		v1.POST("/login", authHandler.Login)
		v1.POST("/register", userHandler.RegisterUser)
		v1.POST("/registerCourse", courseHandler.RegisterCourse)

		authUser := router.Group("/users").Use(authMiddleware(token))

		{
			authUser.POST("/role", roleHandler.CreateRole)
			authUser.GET("/me", userHandler.GetProfile)
			authUser.PUT("/update", userHandler.UpdateProfile)
		}

	}

	return &Router{
		router,
	}, nil

}
