package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func SendNotification(c *gin.Context) {
	var request struct {
		UserID  int    `json:"user_id"`
		Message string `json:"message"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	// ارسال پیام به queue
	// (مثلاً RabbitMQ برای پیام‌ها)
	err := publishMessageToQueue(request.UserID, request.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification sent"})
}

func publishMessageToQueue(userID int, message string) error {
	// اینجا باید کدی برای ارسال پیام به RabbitMQ اضافه کنیم
	return nil
}
