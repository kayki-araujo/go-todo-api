package main

import (
	"log"

	"todo_api/internal/config"
	"todo_api/internal/database"
	"todo_api/internal/handlers"
	"todo_api/internal/middleware"

	"github.com/gin-gonic/gin"

	_ "todo_api/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Todo API
// @version         1.0
// @description     A simple Todo API built with Gin and PostgreSQL.
// @host            localhost:8087
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	pool, err := database.Connect(cfg.DatabaseConfig.ToURL())
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	router := gin.Default()

	// Public — registered on router directly, no auth
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.POST("/auth/register", handlers.NewCreateUserHandler(pool))
	router.POST("/auth/login", handlers.NewLoginHandler(pool, cfg))

	// Protected — isolated group with auth middleware
	protected := router.Group("/")
	protected.Use(middleware.NewAuthMiddleware(cfg))
	{
		protected.GET("/todos", handlers.NewGetAllTodosHandler(pool))
		protected.POST("/todo", handlers.NewCreateTodoHandler(pool))
		protected.GET("/todo/:id", handlers.NewGetTodoHandler(pool))
		protected.PUT("/todo/:id", handlers.NewUpdateTodoHandler(pool))
		protected.DELETE("/todo/:id", handlers.NewDeleteTodoHandler(pool))
	}

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
