package utils

import (
	"github.com/streadway/amqp"
	"log"
)

var conn *amqp.Connection
var channel *amqp.Channel

// اتصال به RabbitMQ
func InitRabbitMQ() {
	var err error
	conn, err = amqp.Dial("amqp://guest:guest@rabbitmq:5672/") // اتصال به RabbitMQ داخل Docker
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %s", err)
	}

	channel, err = conn.Channel()
	if err != nil {
		log.Fatalf("❌ Failed to create a channel: %s", err)
	}

	log.Println("✅ Connected to RabbitMQ")
}

// ارسال پیام به صف RabbitMQ
func PublishMessage(queueName, message string) error {
	// اطمینان از اینکه صف ایجاد شده است
	_, err := channel.QueueDeclare(
		queueName, // نام صف
		true,      // durable
		false,     // auto-delete
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		return err
	}

	// ارسال پیام به صف
	err = channel.Publish(
		"",        // exchange
		queueName, // routing key (queue name)
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		},
	)
	if err != nil {
		log.Printf("❌ Failed to publish message: %s", err)
	}
	return err
}
