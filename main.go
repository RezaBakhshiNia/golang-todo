package main

import (
	"log"
	"os"
	"todo-app/internal/config"
	"todo-app/internal/database"
	"todo-app/internal/handlers"
	"todo-app/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	// Swagger docs
	_ "todo-app/docs"
)

// @title           Todo App API
// @version         1.0
// @description     A Todo management API with user authentication
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@todoapp.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8000
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	log.Println("Starting Todo App Server...")

	config.LoadConfig()
	log.Printf("Config loaded: Port=%s", config.AppConfig.Port)

	database.Connect()

	authHandler := handlers.NewAuthHandler()
	todoHandler := handlers.NewTodoHandler()
	profileHandler := handlers.NewProfileHandler()
	activityHandler := handlers.NewActivityHandler()

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Serve HTML file (this handles the root path "/")
	// Remove the duplicate route - only keep this one
	r.StaticFile("/", "./Todo-UI.html")
	r.StaticFile("/Todo-UI.html", "./Todo-UI.html")
	// r.Static("/static", "./static")

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes (no duplicate root path handler)
	// Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Protected routes
	api := r.Group("/")
	api.Use(middleware.AuthMiddleware())
	{
		api.POST("/todos", todoHandler.CreateTodo)
		api.GET("/todos", todoHandler.GetAllTodos)
		api.GET("/todos/:id", todoHandler.GetTodoByID)
		api.PUT("/todos/:id", todoHandler.UpdateTodo)
		api.DELETE("/todos/:id", todoHandler.DeleteTodo)
	}

	// Optional: Add a health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   log.Default(),
		})
	})

	// Profile routes (protected)
	profile := r.Group("/profile")
	profile.Use(middleware.AuthMiddleware())
	{
		profile.GET("", profileHandler.GetProfile)
		profile.PUT("", profileHandler.UpdateProfile)
		profile.GET("/activities", activityHandler.GetActivityHeatmap)
		profile.GET("/activities/stats", activityHandler.GetActivityStats)
	}

	log.Printf("🚀 Server starting on http://localhost:%s", config.AppConfig.Port)
	log.Printf("📚 Swagger UI available at http://localhost:%s/swagger/index.html", config.AppConfig.Port)
	log.Printf("🌐 Todo App UI available at http://localhost:%s", config.AppConfig.Port)

	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
