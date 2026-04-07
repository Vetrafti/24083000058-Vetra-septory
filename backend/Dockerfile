# Stage 1: Build & Dev
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git and air for hot reloading
RUN apk add --no-cache git
RUN go install github.com/cosmtrek/air@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the binary for production
RUN go build -o main .

# Dev environment will run with "air"
CMD ["air", "-c", ".air.toml"]

# Stage 2: Production
FROM alpine:latest AS production

WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 8080
CMD ["./main"]
