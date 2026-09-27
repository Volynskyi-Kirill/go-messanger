# Go Messenger Microservices

A modern, scalable chat application built with Go, leveraging a microservices architecture. This project is currently **under active development**.

## 🏗 Architecture Overview

The system follows a microservices pattern where each service is responsible for a specific domain. Communication happens via synchronous REST APIs (through the Gateway) and asynchronous events (via RabbitMQ and Kafka).

```mermaid
flowchart LR
    Client[Mobile/Web Client] --> Gateway[API Gateway :8080]

    subgraph Services
        direction TB
        ChatService[Chat Service]
        MessageService[Message Service]
        WSGateway[WS Gateway]
        NotificationService[Notification Service]
    end

    subgraph Infrastructure
        direction TB
        RabbitMQ((RabbitMQ))
        Kafka((Kafka))
        DB[(Shared PostgreSQL)]
    end

    Gateway -->|Auth & Proxy| ChatService
    Gateway -->|Auth & Proxy| MessageService
    Gateway -->|Auth & Proxy| WSGateway

    ChatService <--> RabbitMQ
    MessageService <--> RabbitMQ
    NotificationService <--> RabbitMQ

    MessageService -->|Publish| Kafka
    Kafka -->|Subscribe| WSGateway

    %% Database connections are shared across Gateway and Services (omitted for visual clarity)
```

### Services

- **API Gateway**: The entry point for all client requests.
    - Handles Authentication (Registration, Login, JWT).
    - Manages User Profiles and Search.
    - Acts as a Reverse Proxy, injecting `X-User-ID` headers into requests for internal services.
- **Chat Service**: Manages the lifecycle of chats and group conversations.
    - Chat creation and deletion.
    - Member management (invite, leave, promote to admin).
    - Unread message counters.
- **Message Service**: Dedicated to handling high-volume message data.
    - Message CRUD operations.
    - Chat history retrieval.
    - Message search.
- **WS Gateway**: Handles persistent WebSocket connections for real-time message delivery and notifications. Consumes events from Kafka.
- **Notification Service**: Processes and manages user notifications asynchronously via RabbitMQ.

## 🛠 Tech Stack

- **Language**: [Go (Golang)](https://go.dev/)
- **Framework**: [Gin Gonic](https://gin-gonic.com/) (HTTP Web Framework)
- **Database**: [PostgreSQL](https://www.postgresql.org/) with [GORM](https://gorm.io/)
- **Messaging**: [RabbitMQ](https://www.rabbitmq.com/) & [Apache Kafka](https://kafka.apache.org/) for asynchronous events and message streaming
- **Auth**: JWT (JSON Web Tokens)
- **Infrastructure**: Docker & Docker Compose
- **Task Management**: [Taskfile](https://taskfile.dev/)

## 🚀 Getting Started

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- [Task](https://taskfile.dev/installation/) (optional, but recommended)

### Installation

1. Clone the repository:

    ```bash
    git clone https://github.com/StradaOne/public-go-msg.git
    cd public-go-msg
    ```

2. Set up environment variables:
   Each service has its own `.env.template`, as does the root. Copy them to `.env`:

    ```bash
    cp .env.template .env
    cp gateway/.env.template gateway/.env
    cp chat-service/.env.template chat-service/.env
    cp message-service/.env.template message-service/.env
    cp notification-service/.env.template notification-service/.env
    cp ws-gateway/.env.template ws-gateway/.env
    ```

3. Start infrastructure (DB, RabbitMQ & Kafka):

    ```bash
    task docker-compose-up
    ```

4. Run migrations:
    ```bash
    # Make sure you have golang-migrate installed
    go run gateway/cmd/migrate-cli/main.go up
    ```

### Running the Services

You can run services individually using `go run` or all at once using Docker:

**Using Docker (Development Mode with Hot Reload):**

```bash
task docker-compose-dev-up
```

**Using Go directly:**

```bash
# In separate terminals:
go run gateway/cmd/server/main.go
go run chat-service/cmd/server/main.go
go run message-service/cmd/server/main.go
go run notification-service/cmd/server/main.go
go run ws-gateway/cmd/server/main.go
```

## 📋 Available Commands

We use `Taskfile` to simplify common operations:

| Command           | Description                     |
| ----------------- | ------------------------------- |
| `task dcu`        | Start infrastructure containers |
| `task dcdd`       | Stop infrastructure containers  |
| `task dcc`        | Clean database (remove volumes) |
| `task te`         | Run E2E tests                   |
| `task tu`         | Run unit tests                  |
| `task cm -- name` | Create a new database migration |

## 🧪 Testing

The project includes unit and E2E tests. E2E tests automatically spin up a test database and RabbitMQ instance.

```bash
# Run all tests
task test-all

# Run E2E tests specifically
task test-e2e
```
