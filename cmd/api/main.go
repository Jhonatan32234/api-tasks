package main

import (
	"log"

	"github.com/Jhonatan32234/api-tasks/internal/config"
	"github.com/Jhonatan32234/api-tasks/internal/database"
	"github.com/Jhonatan32234/api-tasks/internal/handlers"
	"github.com/Jhonatan32234/api-tasks/internal/middleware"
	"github.com/Jhonatan32234/api-tasks/internal/repositories"
	"github.com/Jhonatan32234/api-tasks/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	// Conectar a la base de datos
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	// Inicializar repositorios
	userRepo := repositories.NewUserRepository(db)
	taskRepo := repositories.NewTaskRepository(db)

	// Inicializar servicios
	authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpirationHours)
	taskService := services.NewTaskService(taskRepo)

	// Inicializar handlers
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)

	// Configurar router
	router := gin.Default()

	// Configurar CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Rutas públicas
	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}
	}

	// Rutas protegidas
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		tasks := protected.Group("/tasks")
		{
			tasks.GET("", taskHandler.GetTasks)
			tasks.POST("", taskHandler.CreateTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}
	}

	// Iniciar servidor
	log.Printf("Server running on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Error starting server:", err)
	}
}
