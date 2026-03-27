# Message Service API Contract

**Internal Microservice** — This service runs in the local network and is not exposed to the outside. All requests are expected to be routed through an API gateway that authenticates and validates requests.

Base path: `http://message-service:PORT/api/message`

## Authentication

All endpoints require an authenticated user context propagated via the `X-User-ID` header (for example, by an API gateway that validates any incoming JWTs and injects `X-User-ID`).

Example header:

```
X-User-ID: 550e8400-e29b-41d4-a716-446655440000
```

---

## Endpoints

### Health Check

**GET** `/health`

No authentication required. Used for liveness and readiness probes.

**Responses**

`200 OK`

```json
{
    "status": "ok",
    "db": "ok"
}
```

Where `db` is either `"ok"` (database connection available) or `"error"` (database connection failed).

---

### Create

**POST** `/api/message`

**Request body**

```json
{
    "chat_id": "550e8400-e29b-41d4-a716-446655440000",
    "text": "Hello",
    "reply_to_id": "4bef1c37-d76b-480a-889b-31401f970d6a"
}
```

| Field     | Type   | Required | Description            |
| --------- | ------ |----------|------------------------|
| `chat_id` | string   | yes      | Target chat UUID       |
| `text`    | string | yes      | Message content        |
| `reply_to_id`    | string | no       | Target message ID for reply to |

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

`400 Bad Request` — invalid or missing fields, or invalid `X-User-ID` format

```json
{ "error": "<validation details>" }
```

`401 Unauthorized` — missing `X-User-ID` header

```json
{ "error": "X-User-ID header required" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```
---

### Update

**PUT** `/api/message/:chat_id`

**Request body**

```json
{
    "text": "Hello"
}
```

| Field     | Type   | Required | Description            |
| --------- | ------ |----------|------------------------|
| `text`    | string | yes      | Message content        |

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

`400 Bad Request` — invalid or missing fields, or invalid `X-User-ID` format

```json
{ "error": "<validation details>" }
```

`401 Unauthorized` — missing `X-User-ID` header

```json
{ "error": "X-User-ID header required" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```

---

### Get by Chat

**GET** `/api/message/:chat_id`

| Param     | Type | Description    |
| --------- | ---- | -------------- |
| `chat_id` | UUID | Target chat ID |

**Responses**

`200 OK`

```json
{   
    "count": 1,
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

`400 Bad Request` — `chat_id` is not a valid UUID, or invalid `X-User-ID` format

```json
{ "error": "invalid uuid format" }
```

`401 Unauthorized` — missing `X-User-ID` header

```json
{ "error": "X-User-ID header required" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```

---

### Delete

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

`400 Bad Request` — `id` is not a valid UUID, or invalid `X-User-ID` format

```json
{ "error": "invalid uuid format" }
```

`401 Unauthorized` — missing `X-User-ID` header

```json
{ "error": "X-User-ID header required" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```
---

### Search

**POST** `/api/message/search`

**Request body**

```json
{
    "query": "Hello"
}
```

| Field     | Type   | Required | Description             |
| --------- | ------ |----------|-------------------------|
| `query` | string   | yes      | Target query for search |


**Responses**

`200 OK`

```json
{   
    "count": 1,
    "messages": [
        {
            "id": "550e8400-e29b-41d4-a716-446655440000",
            "chat_id": "550e8400-e29b-41d4-a716-446655440001",
            "user_id": "550e8400-e29b-41d4-a716-446655440002",
            "text": "Hello my friend",
            "is_read": false,
            "edited": false,
            "deleted_at": null,
            "created_at": "2026-01-01T10:00:00Z",
            "updated_at": "2026-01-01T10:00:00Z"
        }
    ]
}
```

`401 Unauthorized` — missing `X-User-ID` header

```json
{ "error": "X-User-ID header required" }
```

`500 Internal Server Error`

```json
{ "error": "<error details>" }
```