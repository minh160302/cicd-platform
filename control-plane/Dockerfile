# Build stage
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o main .

# Run stage
FROM alpine:latest

WORKDIR /app

# Install Docker CLI
RUN apk add --no-cache docker-cli

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
