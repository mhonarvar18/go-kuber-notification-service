package routes

import (
	"notification-service/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/send-notification", controllers.SendNotification)
}
