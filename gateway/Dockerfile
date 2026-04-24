FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
COPY shared/ ./shared/

WORKDIR /app/gateway

COPY gateway/go.mod gateway/go.sum ./

RUN go mod download

COPY gateway/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/gateway-bin ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/gateway-bin .

CMD ["./gateway-bin"]
