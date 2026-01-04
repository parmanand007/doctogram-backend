package auth

import (
	"doctogram-backend/handlers"
	"doctogram-backend/middleware"
	"github.com/gin-gonic/gin"
)

func Routes(api *gin.RouterGroup) {

	// Public authentication endpoints
	api.POST("/auth/register", handlers.RegisterHandler)
	api.POST("/auth/login", handlers.LoginHandler)

	// Protected authentication routes
	protected := api.Group("/auth")
	protected.Use(middleware.AuthMiddleware())
	{
		// protected.GET("/me", handlers.MeHandler)
	}
}
