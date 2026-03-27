## Что уже реализовано

### ✅ Auth Service

- Регистрация пользователей
- Вход (логин)
- JWT токены для аутентификации

### ✅ User Service

- Получение профиля пользователя
- Обновление профиля
- Поиск пользователей по имени

### ✅ Инфраструктура

- PostgreSQL база данных
- GORM для работы с БД
- Миграции
- JWT middleware
- Docker Compose

## 🚀 Быстрый старт

```bash
git clone <repository-url>
cd messenger
docker-compose up -d postgres
docker-compose ps
cp .env.example .env
go mod download
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go run cmd/migrate-cli/main.go up
```

### Запустить сервер

```bash
go run cmd/server/main.go
```

### Health Check

```bash
curl http://localhost:8080/health
```

## 📋 Доступные команды

Проект использует [Task](https://taskfile.dev/) для управления задачами. Установите Task, если еще не установлен:

```bash
# macOS
brew install go-task/tap/go-task

# Linux
sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b ~/.local/bin

# или через go
go install github.com/go-task/task/v3/cmd/task@latest
```

### Миграции

```bash
# Создать новую миграцию
task cm -- create_users

# Применить миграции (через golang-migrate)
go run cmd/migrate-cli/main.go up

# Откатить последнюю миграцию
go run cmd/migrate-cli/main.go down
```

`cmd/migrate/main.go` сохранен для обратной совместимости.

### Docker контейнеры

```bash
# Запустить контейнеры (PostgreSQL)
task docker-compose-up

# Остановить контейнеры
task docker-compose-down

# Удалить контейнеры и volumes (очистка БД)
task docker-compose-clean
```

### Тестирование

```bash
# Запустить unit-тесты
task test-unit

# Запустить E2E тесты (автоматически запускает тестовую БД)
task test-e2e

# Запустить все тесты
task test-all

# Управление тестовой БД вручную
task db-test-up      # Запустить тестовую БД
task db-test-down    # Остановить тестовую БД
```

### Список всех команд

```bash
# Показать все доступные команды
task --list
```
