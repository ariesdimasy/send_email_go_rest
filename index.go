package main

import (
	"log"

	"send_email_go_rest/config"
	"send_email_go_rest/handlers"
	"send_email_go_rest/lib"
	"send_email_go_rest/repositories"
	"send_email_go_rest/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: .env tidak ditemukan, menggunakan environment variable sistem")
	}

	db := config.ConnectPgsql()

	scheduler := lib.StartScheduler()
	defer scheduler.Stop()

	r := gin.Default()

	userRepository := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepository)
	userHandler := handlers.NewUserHandler(userService)

	emailHandler := handlers.NewEmailHandler()

	routerGroup := r.Group("/api")
	userHandler.SetupRoutes(routerGroup)
	emailHandler.SetupRoutes(routerGroup)

	if err := r.Run(); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
