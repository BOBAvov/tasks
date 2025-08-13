# -------- Builder --------
FROM golang:1.24-bookworm AS builder

WORKDIR /src

# Кэшируем зависимости
COPY go.mod .
RUN go mod download

# Исходники
COPY . .

# Сборка бинаря
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tasks ./cmd/api

# -------- Runtime --------
FROM gcr.io/distroless/static:nonroot

WORKDIR /app

# Бинарник
COPY --from=builder /out/tasks /app/tasks

# Экспонируем порт приложения
EXPOSE 8080

# По умолчанию запускаем на :8080, буфер логгера 1024, shutdown timeout 10s
ENTRYPOINT ["/app/tasks"]
CMD ["-addr=:8080", "-log-buffer=1024", "-shutdown-timeout=10s"]