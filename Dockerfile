# ---- Build stage ----
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Cache dependencies first (these layers change rarely)
COPY go.mod go.sum ./
RUN go mod download

# Copy all source code
COPY . .

# Build a statically-linked binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /app/server ./cmd/main.go

# ---- Runtime stage (tiny image, ~15 MB) ----
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy only the compiled binary — Go embeds all code at compile time,
# no .go source files are needed at runtime.
COPY --from=builder /app/server .

# The server reads all config from environment variables:
#   ENV, PORT, MONGODB_CONNECTION_URL, REDIS_ADDR, REDIS_PASSWORD,
#   GOOGLE_APPLICATION_CREDENTIALS, ALLOWED_ORIGINS
# Set them via `docker run -e` or docker-compose.

EXPOSE 8080

CMD ["./server"]
