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
go run cmd/migrate/main.go up
```

### Запустить сервер
```bash
go run cmd/server/main.go
```

### Health Check
```bash
curl http://localhost:8080/health
```