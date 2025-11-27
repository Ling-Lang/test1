FROM golang:1.21-alpine AS builder

WORKDIR /app

# Abhängigkeiten kopieren und laden
COPY go.mod go.sum ./
RUN go mod download

# Quellcode kopieren
COPY . .

# Binary bauen (statisch gelinkt)
RUN CGO_ENABLED=0 GOOS=linux go build -o discord-bot main.go

# --- Run Stage ---
FROM alpine:latest

WORKDIR /root/

# Das Zertifikats-Paket ist wichtig für HTTPS (Discord API)
RUN apk --no-cache add ca-certificates

# Kopiere nur das fertige Binary aus der Build-Stage
COPY --from=builder /app/discord-bot .

# Startbefehl
CMD ["./discord-bot"]