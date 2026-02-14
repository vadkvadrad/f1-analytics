# Dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/f1-analytics ./cmd/bot/main.go

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Копируем собранный бинарник
COPY --from=builder /app/f1-analytics .

# Порт не нужен (CLI-приложение), но оставим на будущее
EXPOSE 8080

CMD ["./f1-analytics"]