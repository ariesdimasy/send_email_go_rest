package config

import (
	"fmt"

	"send_email_go_rest/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectPgsql() *gorm.DB {

	DB_HOST := GetEnv("DB_HOST", "localhost")
	DB_PORT := GetEnv("DB_PORT", "5432")
	DB_USER := GetEnv("DB_USER", "postgres")
	DB_PASSWORD := GetEnv("DB_PASSWORD", "postgres")
	DB_NAME := GetEnv("DB_NAME", "gintoki_db")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta", DB_HOST, DB_USER, DB_PASSWORD, DB_NAME, DB_PORT)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		panic("failed to migrate database")
	}

	fmt.Println("Database migrated successfully")

	return db
}
