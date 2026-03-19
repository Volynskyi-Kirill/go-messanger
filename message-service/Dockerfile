FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY events/ ./events/

WORKDIR /app/message-service

COPY message-service/go.mod message-service/go.sum ./

RUN go mod download

COPY message-service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/message-bin ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/message-bin .

CMD ["./message-bin"]