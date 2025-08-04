📚 notification-service - README
Description:
notification-service is a Go-based service built with the Gin framework that handles notifications. The service sends messages to users (or other systems) using RabbitMQ as the message broker. This service is part of a broader system where users sign up, and notifications are sent to them via RabbitMQ.

Features:
Signup notification: After a user registers, a message is placed in the RabbitMQ queue to notify the user.

RabbitMQ integration: The service uses RabbitMQ to handle the queuing of notifications.

Gin Framework: Lightweight web framework for building the API.

🚀 Quick Start
Prerequisites:
Docker installed (for RabbitMQ and PostgreSQL).

Go installed (for building and running the service locally).

1. Clone the repository:
bash
Copy
git clone https://github.com/yourusername/notification-service.git
cd notification-service
2. Install dependencies:
bash
Copy
go mod tidy
3. Set up RabbitMQ and PostgreSQL using Docker Compose:
Make sure your docker-compose.yml file is properly configured as shown below. This configuration will launch RabbitMQ, PostgreSQL, and your service.

yaml
Copy
version: '3.8'

services:
  notification-service:
    build: ./notification-service
    ports:
      - "8081:8081"
    depends_on:
      - db
      - rabbitmq
    networks:
      - backend

  db:
    image: postgres:15
    restart: always
    environment:
      POSTGRES_DB: authdb
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes:
      - pgdata:/var/lib/postgresql/data
    networks:
      - backend

  rabbitmq:
    image: "rabbitmq:3-management"
    restart: always
    ports:
      - "15672:15672"  # Web UI
      - "5672:5672"    # RabbitMQ port
    networks:
      - backend

volumes:
  pgdata:

networks:
  backend:
4. Build and run with Docker Compose:
bash
Copy
docker-compose up --build
This will start all the services: your notification-service, RabbitMQ, and PostgreSQL.

5. Access the RabbitMQ management interface (optional):
You can access RabbitMQ's management interface at http://localhost:15672 with the default credentials:

Username: guest

Password: guest

🧪 Testing the Service
1. Send a notification request:
After running the Docker Compose setup, you can test the /send-notification endpoint using curl or Postman.

Example request:

bash
Copy
curl -X POST http://localhost:8081/send-notification \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "message": "Welcome to the platform!"}'
This will simulate sending a notification to a user with the provided message.

🔧 Configuration
The service uses environment variables to configure the RabbitMQ connection.

RABBITMQ_URL: RabbitMQ connection string (default: amqp://guest:guest@localhost:5672/).

DB_HOST: PostgreSQL host (default: localhost).

DB_PORT: PostgreSQL port (default: 5432).

DB_USER: PostgreSQL user (default: postgres).

DB_PASSWORD: PostgreSQL password (default: postgres).

DB_NAME: PostgreSQL database name (default: authdb).

You can use a .env file to load these values in development.

📦 Dockerization
If you want to run the notification-service in isolation, you can use the provided Dockerfile and docker-compose.yml.

Running the service without Docker Compose:
bash
Copy
docker build -t notification-service .
docker run -p 8081:8081 notification-service
🔧 Common Commands
Run the service locally:

bash
Copy
go run main.go
Build the service:

bash
Copy
go build -o notification-service
⚡ Contribution
Fork this repository.

Create a new branch (git checkout -b feature-name).

Commit your changes (git commit -am 'Add feature').

Push to the branch (git push origin feature-name).

Create a new Pull Request.

📄 License
This project is licensed under the MIT License - see the LICENSE file for details.

