📚 notification-service - README
Description:
notification-service is a Go-based service built with the Gin framework that handles notifications. The service sends messages to users (or other systems) using RabbitMQ as the message broker. This service is part of a broader system where users sign up, and notifications are sent to them via RabbitMQ.

Features:
Signup notification: After a user registers, a message is placed in the RabbitMQ queue to notify the user.

RabbitMQ integration: The service uses RabbitMQ to handle the queuing of notifications.

Gin Framework: Lightweight web framework for building the API.