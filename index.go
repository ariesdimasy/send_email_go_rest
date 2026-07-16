package main

import (
	"log"

	"send_email_go_rest/lib"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: .env tidak ditemukan, menggunakan environment variable sistem")
	}

	scheduler := lib.StartScheduler()
	defer scheduler.Stop()

	r := gin.Default()
	r.GET("/", homeHandler)
	r.GET("/api/send-email", sendEmailHandler)

	if err := r.Run(); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
