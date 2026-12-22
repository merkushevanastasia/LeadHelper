# LeadHelper

LeadHelper — система управления проектами и декомпозициями задач.

## Технологии

- Go (единый бинарник), gin — HTTP-сервер
- PostgreSQL (docker-compose, порт 5433) — внешняя база данных
- go-jet — построение SQL; миграции — embed.FS + идемпотентный SQL
- resty — HTTP-клиент для Jira
- golang-jwt — JWT-токены; bcrypt — хеширование паролей
- google/wire — внедрение зависимостей

## Запуск

```bash
go build -o leadhelper ./cmd/server
./leadhelper
```

```bash
docker compose up -d postgres
```

Сервер слушает `:8080`, подключается к внешнему PostgreSQL (`config/database.json` или `LEADHELPER_DSN`, порт 5433),
применяет миграции
и раздаёт фронтенд по адресу http://localhost:8080. Данные хранятся в
docker-томе PostgreSQL и переживают перезапуски приложения.

## Тесты

```bash
go test ./internal/... -count=1
go test ./internal/... -count=1 -coverpkg=./internal/... -coverprofile=cover.out
go tool cover -func=cover.out | tail -1
```
