package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name" gorm:"unique;size:255;not null"`
	Email    string `json:"email" gorm:"unique;size:255;not null"`
	Password string `json:"password" gorm:"size:255;not null"`
	Title    string `json:"title" gorm:"size:255"`
}

type RegisterUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type RegisterUserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
	Email string `json:"email"`
}
