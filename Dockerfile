FROM golang:1.24.5-alpine AS builder

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct

# نصب وابستگی‌ها
COPY go.mod go.sum ./
RUN go mod download

# کپی کدها و ساخت اپلیکیشن
COPY . .
RUN go build -o notification-service

# مرحله نهایی: استفاده از تصویر سبک‌تر برای اجرای اپلیکیشن
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/notification-service .

EXPOSE 8081

CMD ["./notification-service"]
