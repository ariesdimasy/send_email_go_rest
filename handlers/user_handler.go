package handlers

import (
	"net/http"
	"send_email_go_rest/models"
	"send_email_go_rest/services"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *userHandler {
	return &userHandler{userService: userService}
}

func (uh *userHandler) SetupRoutes(router *gin.RouterGroup) {
	userGroup := router.Group("/users")
	{
		userGroup.POST("/register", uh.RegisterUser)
		userGroup.GET("/:email", uh.FindUserByEmail)
	}
}

func (uh *userHandler) RegisterUser(ctx *gin.Context) {
	var req models.RegisterUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := uh.userService.RegisterUser(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (uh *userHandler) FindUserByEmail(ctx *gin.Context) {
	email := ctx.Param("email")
	user, err := uh.userService.FindUserByEmail(email)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	ctx.JSON(http.StatusOK, user)
}
