package main

import (
	"log"
	"myapp/internal/db"
	"myapp/internal/handlers"
	"myapp/internal/middlewave"
	"myapp/internal/repository"
	"myapp/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	db, err := db.ConnectDB()
	if err != nil {
		log.Fatal("failed connect to db: ", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	authService := services.NewAuthService(userService)

	userHandler := handlers.NewUserHandler(userService)
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()
	userHandler.RegisterRouters(r)

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	authGroup := r.Group("/")
	authGroup.Use(middlewave.AuthMiddlewave())
	authGroup.GET("/me", authHandler.Me)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
