package handlers

import (
	"net/http"
	"send_email_go_rest/lib"

	"github.com/gin-gonic/gin"
)

type EmailHandler struct{}

func NewEmailHandler() *EmailHandler {
	return &EmailHandler{}
}

func (eh *EmailHandler) SetupRoutes(router *gin.RouterGroup) {
	router.GET("/", eh.HomeHandler)
	router.GET("/api/send-email", eh.SendEmailHandler)
}

func (eh *EmailHandler) SendEmailHandler(c *gin.Context) {
	toEmail := c.Query("email")
	if toEmail == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "query param 'email' wajib diisi",
		})
		return
	}

	if err := lib.SendEmailToAddress(toEmail); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "email berhasil dikirim ke " + toEmail,
	})
}

func (eh *EmailHandler) HomeHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Send Email API aktif",
	})
}
