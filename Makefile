ifneq (,$(wildcard ./.env.test))
    include .env.test
    export
endif

DOCKER_COMPOSE_TEST = docker-compose -f docker-compose.test.yml

.PHONY: test-unit test-e2e db-test-up db-test-down test-all

test-unit:
	go test -v ./internal/...

db-test-up:
	@echo "🐘 Starting test database..."
	$(DOCKER_COMPOSE_TEST) up -d
	@echo "⏳ Waiting for database to be ready..."
	@until $(DOCKER_COMPOSE_TEST) exec test-db pg_isready -U postgres; do sleep 1; done
	@echo "🛠 Running migrations..."
	go run cmd/migrate/main.go up

db-test-down:
	@echo "🛑 Stopping test database..."
	$(DOCKER_COMPOSE_TEST) down

test-e2e: db-test-up
	@echo "🛠 Running migrations..."
	go run cmd/migrate/main.go up
	@echo "🚀 Running E2E tests..."
	go test -v -count=1 ./test/e2e/...; \
	make db-test-down; \

test-all: test-unit test-e2e