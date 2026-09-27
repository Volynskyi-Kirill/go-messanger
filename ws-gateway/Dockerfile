FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/

COPY ws-gateway/go.mod ws-gateway/go.sum ./ws-gateway/

WORKDIR /app/ws-gateway

RUN go mod download

COPY ws-gateway/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/ws-gateway-bin ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/ws-gateway-bin .

CMD ["./ws-gateway-bin"]
