    FROM golang:1.23-alpine AS builder
    WORKDIR /app
    # Копируем файлы модулей и скачиваем зависимости
    COPY go.mod go.sum ./
    RUN go mod download
    # Копируем остальной код и собираем бинарник
    COPY . .
    RUN go build -o main ./cmd/main.go

    FROM alpine:latest
    WORKDIR /root/
    COPY --from=builder /app/main .
    # Если у тебя есть файл .env, раскомментируй строку ниже
    # COPY .env . 
    EXPOSE 8080
    CMD ["./main"]