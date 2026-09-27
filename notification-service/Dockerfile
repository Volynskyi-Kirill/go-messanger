FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/

WORKDIR /app/notification-service

COPY notification-service/go.mod notification-service/go.sum ./

RUN go mod download

COPY notification-service/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/notification-bin ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/notification-bin .

CMD ["./notification-bin"]