# Dockerfile
FROM golang:1.24.3-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build API
RUN go build -o main cmd/api/main.go
# Build Seeder
RUN go build -o seeder cmd/seeder/main.go

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/seeder .
COPY --from=builder /app/.env .

CMD ["./main"]
