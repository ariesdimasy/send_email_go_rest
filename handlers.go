package main

import (
	"net/http"

	"send_email_go_rest/lib"

	"github.com/gin-gonic/gin"
)

func homeHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Send Email API aktif",
	})
}

func sendEmailHandler(c *gin.Context) {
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
