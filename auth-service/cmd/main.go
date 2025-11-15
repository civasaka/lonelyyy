package main

import (
	"example.com/authservice/auth-service/internal/config"
	"example.com/authservice/auth-service/internal/database"
	auth_handler "example.com/authservice/auth-service/internal/handler"
	repository "example.com/authservice/auth-service/internal/repository"
	auth_service "example.com/authservice/auth-service/internal/service"
	"fmt"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	db, err := db_postgre.NewPostgresPool(cfg)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to DB: %v", err))
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authSvc := auth_service.NewAuthService(userRepo)
	authHandler := auth_handler.NewAuthHandler(authSvc)

	router := gin.Default()

	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)
	router.POST("/refresh", authHandler.Refresh)
	router.GET("/confirm", authHandler.ConfirmEmail)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello World",
		})
	})

	// Запуск сервера
	router.Run(":8080")
}
