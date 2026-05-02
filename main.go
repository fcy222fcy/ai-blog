package main

import (
	"ai-blog/config"
	"ai-blog/controller"
	"ai-blog/middleware"
	"ai-blog/model"
	"ai-blog/repository"
	"ai-blog/service"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate models
	if err := db.AutoMigrate(
		&model.User{},
		&model.Article{},
		&model.Category{},
		&model.Tag{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database connected and migrated successfully")

	// Seed sample data
	if err := config.SeedData(db); err != nil {
		log.Println("Failed to seed data:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)
	articleService := service.NewArticleService(articleRepo)
	aiService := service.NewAIService()

	// Initialize controllers
	userController := controller.NewUserController(userService)
	articleController := controller.NewArticleController(articleService)
	aiController := controller.NewAIController(aiService)
	uploadController := controller.NewUploadController()

	// Setup router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Static file server for uploads
	r.Static("/uploads", "./uploads")

	// Public routes
	api := r.Group("/api/v1")
	{
		// Auth routes
		api.POST("/auth/register", userController.Register)
		api.POST("/auth/login", userController.Login)

		// Public article routes
		api.GET("/articles", articleController.GetList)
		api.GET("/articles/:id", articleController.GetByID)
	}

	// Protected routes
	authorized := api.Group("/")
	authorized.Use(middleware.AuthMiddleware())
	{
		// User routes
		authorized.GET("/user/profile", userController.GetProfile)

		// Article routes
		authorized.POST("/articles", articleController.Create)
		authorized.GET("/articles/my", articleController.GetMyArticles)
		authorized.PUT("/articles/:id", articleController.Update)
		authorized.DELETE("/articles/:id", articleController.Delete)

		// AI routes
		authorized.POST("/ai/chat", aiController.Chat)
		authorized.POST("/ai/generate-article", aiController.GenerateArticle)
		authorized.POST("/ai/continue-writing", aiController.ContinueWriting)
		authorized.POST("/ai/rewrite", aiController.Rewrite)
		authorized.POST("/ai/generate-title", aiController.GenerateTitle)
		authorized.POST("/ai/generate-summary", aiController.GenerateSummary)
		authorized.POST("/ai/generate-outline", aiController.GenerateOutline)
		authorized.POST("/ai/polish", aiController.Polish)
		authorized.POST("/ai/translate", aiController.Translate)
		authorized.POST("/ai/expand", aiController.Expand)
		authorized.POST("/ai/simplify", aiController.Simplify)
		authorized.GET("/ai/status", aiController.CheckStatus)

		// Upload routes
		authorized.POST("/upload/image", uploadController.UploadImage)
		authorized.POST("/upload/avatar", uploadController.UploadAvatar)
	}

	// Get port from env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	// 允许外部访问，使用 0.0.0.0
	if err := r.Run("0.0.0.0:" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
