# Notification Service API Contract

**Internal Microservice** — This service runs in the local network and is not exposed to the outside. It consumes message-related events from RabbitMQ and provides a health endpoint for probes.

Base path: `http://notification-service:PORT/api/notifications`

---

## Endpoints

### Health Check

**GET** `/api/notifications/health`

No authentication required. Used for liveness and readiness probes.

**Responses**

`200 OK`

```json
{
    "status": "ok",
    "db": "ok"
}
```

Where `db` is either `"ok"` (RabbitMQ connection available) or `"error"` (RabbitMQ connection failed).

---

## Event Contract (RabbitMQ)

The service consumes events from RabbitMQ queue `notifications`.

### Routing Key: `message.created`

**Payload**

```json
{
    "message_id": "550e8400-e29b-41d4-a716-446655440000",
    "chat_id": "550e8400-e29b-41d4-a716-446655440001",
    "sender_id": "550e8400-e29b-41d4-a716-446655440002",
    "text": "Hello"
}
```

| Field        | Type   | Required | Description              |
| ------------ | ------ | -------- | ------------------------ |
| `message_id` | string | yes      | Created message UUID     |
| `chat_id`    | string | yes      | Chat UUID                |
| `sender_id`  | string | yes      | Sender user UUID         |
| `text`       | string | yes      | Message text             |

### Routing Key: `message.read`

**Payload**

```json
{
    "chat_id": "550e8400-e29b-41d4-a716-446655440001",
    "reader_id": "550e8400-e29b-41d4-a716-446655440003",
    "sender_id": "550e8400-e29b-41d4-a716-446655440002"
}
```

| Field       | Type   | Required | Description      |
| ----------- | ------ | -------- | ---------------- |
| `chat_id`   | string | yes      | Chat UUID        |
| `reader_id` | string | yes      | Reader user UUID |
| `sender_id` | string | yes      | Sender user UUID |
