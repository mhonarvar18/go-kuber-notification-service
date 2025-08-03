package main

import (
	"notification-service/routes"
	"notification-service/utils" // اضافه کردن پکیج utils برای اتصال به RabbitMQ
	"github.com/gin-gonic/gin"
)

func main() {
	// اتصال به RabbitMQ
	utils.InitRabbitMQ() // استفاده از تابع صحیح برای اتصال به RabbitMQ

	// ساخت gin router
	r := gin.Default()

	// تنظیم روت‌ها
	routes.SetupRoutes(r)

	// اجرا
	r.Run(":8081")
}
