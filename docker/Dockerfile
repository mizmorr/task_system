ARG HTTP_PROXY
# ----------------------------------------
# Stage 1: Build
# ----------------------------------------
FROM golang:1.25-alpine AS builder

# Для Alpine: установим git, ca-certificates, tzdata
RUN apk add --no-cache git ca-certificates tzdata

# Работаем в модуле
WORKDIR /app

# Копируем go.mod и go.sum для кеша зависимостей
COPY go.mod go.sum ./

# Загружаем зависимости (caching)
RUN go mod download

# Копируем весь код
COPY . .

# Сборка бинарника
# - static linking
# - отключение отладочной информации
# - output в /app/bin/app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/app ./cmd/task_service

# ----------------------------------------
# Stage 2: Final image
# ----------------------------------------
FROM gcr.io/distroless/base-debian11

# Устанавливаем директорию приложения
WORKDIR /app

# Копируем бинарник из builder stage
COPY --from=builder /app/bin/app ./app

# Используем non-root user
USER nonroot:nonroot

# Порт приложения
EXPOSE 8080

# Точка входа
ENTRYPOINT ["/app/app"]