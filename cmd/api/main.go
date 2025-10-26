package main

import (
	"gin-crud-api/internal/config"
	"gin-crud-api/internal/persistence/models"
	"gin-crud-api/pkg/database"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}

	if err := db.AutoMigrate(&models.UserModel{}); err != nil {
		log.Fatalf("unable to auto migrate: %v", err)
	}

	redisClient, err := database.ConnectRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("All database connections established successfully!")
	log.Printf("MySQL: %v", db)
	log.Printf("Redis: %v", redisClient)

	r := gin.Default()
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"status":  "ok",
			"mysql":   "connected",
			"redis":   "connected",
			"message": "Server is running",
		})
	})

	log.Printf("🚀 Server starting on port %s", cfg.Server.Port)

	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
