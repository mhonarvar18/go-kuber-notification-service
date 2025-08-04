package controllers

import (
	"notification-service/utils" // فرض بر این است که در utils این کد رو برای اتصال به RabbitMQ نوشتید
	"github.com/gin-gonic/gin"
	"net/http"
)

func SendNotification(c *gin.Context) {
	var request struct {
		UserID  int    `json:"user_id"`
		Message string `json:"message"`
	}

	// Bind the JSON data to the request struct
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	// ارسال پیام به صف RabbitMQ
	err := publishMessageToQueue(request.UserID, request.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification sent"})
}

func publishMessageToQueue(userID int, message string) error {
	// ارسال پیام به RabbitMQ
	// استفاده از متد PublishMessage که در utils قرار داده‌ایم
	queueName := "notifications" // نام صف که پیام‌ها به آن ارسال می‌شود
	return utils.PublishMessage(queueName, message)
}
