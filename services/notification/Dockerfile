# --- BUILD IMAGE
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/notification ./cmd/main.go

# --- FINAL IMAGE
FROM alpine:3.21

RUN apk add --no-cache ca-certificates && \
    adduser -D appuser && \
    mkdir -p /app/logs && \
    chown -R appuser:appuser /app

WORKDIR /app

COPY --from=builder /app/notification /app/notification

USER appuser

CMD ["./notification"]
