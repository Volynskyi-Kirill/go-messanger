FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/

WORKDIR /app/chat-service

COPY chat-service/go.mod chat-service/go.sum ./

RUN go mod download

COPY chat-service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/chat-bin ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/chat-bin .

CMD ["./chat-bin"]