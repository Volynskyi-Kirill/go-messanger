# Message Service API Contract

Base path: `/api/message`

All endpoints require a valid JWT in the `Authorization: Bearer <token>` header.

---

## Endpoints

### Create Message

**POST** `/api/message`

**Request body**

```json
{
    "chat_id": "550e8400-e29b-41d4-a716-446655440000",
    "text": "Hello"
}
```

| Field     | Type   | Required | Description      |
| --------- | ------ | -------- | ---------------- |
| `chat_id` | UUID   | yes      | Target chat UUID |
| `text`    | string | yes      | Message content  |

**Responses**

`200 OK`

```json
{
    "message": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "chat_id": "550e8400-e29b-41d4-a716-446655440001",
        "user_id": "550e8400-e29b-41d4-a716-446655440002",
        "text": "Hello",
        "is_read": false,
        "edited": false,
        "deleted_at": null,
        "created_at": "2026-01-01T10:00:00Z",
        "updated_at": "2026-01-01T10:00:00Z"
    }
}
```

`400 Bad Request` — invalid or missing fields

```json
{ "error": "<validation details>" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```

---

### Get Messages by Chat

**GET** `/api/message/:chat_id`

| Param     | Type | Description    |
| --------- | ---- | -------------- |
| `chat_id` | UUID | Target chat ID |

**Responses**

`200 OK`

```json
{
    "messages": [
        {
            "id": "550e8400-e29b-41d4-a716-446655440000",
            "chat_id": "550e8400-e29b-41d4-a716-446655440001",
            "user_id": "550e8400-e29b-41d4-a716-446655440002",
            "text": "Hello",
            "is_read": false,
            "edited": false,
            "deleted_at": null,
            "created_at": "2026-01-01T10:00:00Z",
            "updated_at": "2026-01-01T10:00:00Z"
        }
    ]
}
```

`400 Bad Request` — `chat_id` is not a valid UUID

```json
{ "error": "invalid uuid format" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```

---

### Delete Message

**DELETE** `/api/message/:id`

| Param | Type | Description          |
| ----- | ---- | -------------------- |
| `id`  | UUID | Message ID to delete |

**Responses**

`200 OK`

```json
{
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "message": "deleted"
}
```

`400 Bad Request` — `id` is not a valid UUID

```json
{ "error": "invalid uuid format" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```
