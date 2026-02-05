package app

import (
	_ "service-auth/docs"
	"service-auth/internal/delivery"
	"service-auth/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(authHandler *delivery.AuthHandler) *gin.Engine {

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 公開路由
	auth := r.Group("/auth")
	{
		//auth.POST("/register", authHandler.LoginHandler())
		auth.POST("/login", authHandler.LoginHandler())
	}

	// 受保護路由
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/profile", authHandler.GetProfileHandler()) // 範例：獲取個人資料
	}

	return r
}
