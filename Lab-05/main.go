package main

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"incident-tracker/config"
	"incident-tracker/database"
	_ "incident-tracker/docs" // згенерована командою swag init
	"incident-tracker/handlers"
	"incident-tracker/middleware"
)

// @title           Incident Tracker API
// @version         1.0
// @description     REST-сервіс обліку технічних інцидентів (Gin + GORM + PostgreSQL + JWT).
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введіть: Bearer <ваш_JWT_токен>
func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("[GORM] %v", err)
	}

	secret := config.Getenv("JWT_SECRET", "dev-secret-change-me")
	port := config.Getenv("PORT", "8080")
	h := handlers.New(db, secret)

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		// Публічні маршрути
		api.POST("/auth/register", h.RegisterHandler)
		api.POST("/auth/login", h.LoginHandler)
		api.GET("/incidents", h.ListIncidentsHandler)
		api.GET("/incidents/:id", h.GetIncidentHandler)

		// Захищені маршрути (потрібен JWT)
		protected := api.Group("/incidents")
		protected.Use(middleware.AuthMiddleware(secret))
		{
			protected.POST("", h.CreateIncidentHandler)
			protected.PATCH("/:id/status", h.UpdateStatusHandler)
			protected.DELETE("/:id", h.DeleteIncidentHandler)
		}
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Printf("[СЕРВЕР] Сервіс успішно запущено на http://localhost:%s", port)
	log.Printf("[СЕРВЕР] Swagger UI доступний за адресою: http://localhost:%s/swagger/index.html", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("[СЕРВЕР] %v", err)
	}
}
