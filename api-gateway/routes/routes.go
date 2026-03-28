package routes

import (
	"github.com/niyas/api-gateway/controllers"
	"github.com/niyas/api-gateway/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	authCtrl *controllers.AuthController,
	videoCtrl *controllers.VideoController,
) {
	// ─── Public routes (no token needed) ───
	auth := r.Group("/auth")
	{
		auth.POST("/register", authCtrl.Register)
		auth.POST("/login", authCtrl.Login)
	}

	// ─── Protected routes (JWT required) ───
	videos := r.Group("/videos", middleware.AuthMiddleware())
	{
		// Define specific routes BEFORE parameterized routes
		videos.POST("/upload", videoCtrl.Upload)
		videos.GET("", videoCtrl.List)
		videos.GET("/:id", videoCtrl.GetVideo)
	}
}
