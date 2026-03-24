# Build stage
FROM golang:1.25.1 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Сборка сервисов
RUN CGO_ENABLED=0 GOOS=linux go build -o service ./cmd/booking/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o migrator ./cmd/migrator/main.go

# Runtime stage
FROM alpine:3.18
WORKDIR /app

# Копируем бинарники и конфиги
COPY --from=builder /app/service ./service
COPY --from=builder /app/migrator ./migrator
COPY --from=builder /app/config ./config
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

# По умолчанию запускаем сервис
CMD ["./service", "--config=./config/dev.yaml"]