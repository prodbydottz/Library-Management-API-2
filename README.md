# Library Management API — Go + PostgreSQL + JWT

Library Management API на Go с PostgreSQL, JWT-аутентификацией, ролевой авторизацией, транзакциями и автоматизированными тестами.

## Запуск

1. Установи Go 1.22+ и PostgreSQL 14+.
2. Создай базу данных и примени миграцию:

```bash
createdb library_db
psql -d library_db -f migrations/001_init.sql
```

3. Создай файл `.env` на основе `.env.example`:

```bash
cp .env.example .env
```

Заполни `DATABASE_URL` и `JWT_SECRET`.

4. Установи зависимости и запусти сервер:

```bash
go mod tidy
go run ./cmd/server
```

Проверка:

```bash
go build ./...
go vet ./...
go test ./...
```

## PostgreSQL

Подключение настраивается через переменную окружения:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/library_db?sslmode=disable
JWT_SECRET=change-this-to-a-long-random-secret
PORT=8080
```

Все SQL-запросы параметризованы, что защищает от SQL-инъекций. Данные хранятся в PostgreSQL и сохраняются после перезапуска приложения.

## Создание администратора

1. Зарегистрируй пользователя через `POST /api/auth/register`.
2. Повысь роль до `ADMIN`:

```bash
psql "$DATABASE_URL" -f migrations/002_create_admin.sql \
  -v admin_email="'admin@example.com'"
```

## JWT

После успешного логина API возвращает JWT со сроком действия 24 часа:

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"login":"admin@example.com","password":"admin-password"}'
```

Для защищённых endpoints добавляй заголовок:

```bash
curl -H "Authorization: Bearer <JWT>" http://localhost:8080/api/books
```

## Архитектура

```text
cmd/server          — запуск приложения
internal/models     — структуры данных
internal/handlers   — HTTP-обработчики
internal/services   — бизнес-правила и валидация
internal/repository — SQL-запросы и работа с PostgreSQL
internal/database   — подключение к PostgreSQL
internal/middleware — логирование, JWT, роли
internal/router     — маршрутизация
migrations          — SQL-схема и повышение роли
```

HTTP-обработчики не выполняют SQL напрямую: они обращаются к services, а services — к repository.

## Endpoints

| Метод | Endpoint | Доступ |
|---|---|---|
| GET | `/api/health` | публичный |
| GET | `/api/health/db` | публичный |
| POST | `/api/auth/register` | публичный |
| POST | `/api/auth/login` | публичный |
| GET | `/api/auth/me` | JWT |
| GET | `/api/books` | USER, ADMIN |
| GET | `/api/books/search?q=` | USER, ADMIN |
| GET | `/api/books/{id}` | USER, ADMIN |
| POST | `/api/books` | ADMIN |
| PUT | `/api/books/{id}` | ADMIN |
| DELETE | `/api/books/{id}` | ADMIN |
| GET | `/api/readers` | ADMIN |
| GET | `/api/readers/{id}` | ADMIN |
| POST | `/api/readers` | ADMIN |
| PUT | `/api/readers/{id}` | ADMIN |
| DELETE | `/api/readers/{id}` | ADMIN |
| GET | `/api/readers/{id}/loans` | ADMIN |
| GET | `/api/loans` | ADMIN |
| POST | `/api/loans` | ADMIN |
| PUT | `/api/loans/{id}/return` | ADMIN |
| GET | `/api/statistics` | ADMIN |
| GET | `/api/statistics/books` | ADMIN |
| GET | `/api/statistics/readers` | ADMIN |
| GET | `/api/statistics/loans` | ADMIN |

## Формат ответа

```json
{
  "statusCode": 200,
  "isSuccess": true,
  "result": {},
  "errorCode": null,
  "errorMessage": null
}
```

Ошибки используют коды `400`, `401`, `403`, `404`, `409`, `500` и `503`.

## Бизнес-правила

- У читателя может быть не более 5 активных выдач.
- Выдача возможна только при наличии доступного экземпляра.
- Неактивный читатель не может получить книгу.
- Повторный возврат одной выдачи запрещён.
- Книгу или читателя с активными выдачами нельзя удалить.
- Выдача и возврат выполняются в PostgreSQL-транзакции с блокировкой строк (`FOR UPDATE`).
- При конкурентной выдаче последнего экземпляра успешно завершается только одна операция.

## Тесты

```bash
go test ./...
```

Интеграционные тесты PostgreSQL запускаются при наличии переменной:

```bash
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/library_db?sslmode=disable"
go test ./...
```

## Проверка 20 сценариев

Запусти сервер, создай администратора и выполни:

```bash
chmod +x scripts/test_scenarios.sh
ADMIN_EMAIL=admin@example.com \
ADMIN_PASSWORD=admin-password \
./scripts/test_scenarios.sh
```

Скрипт проверяет health, регистрацию, дубликат email, логин, JWT, роли USER/ADMIN, CRUD книг, выдачу, возврат, повторный возврат, SQL-инъекцию и статистику.
