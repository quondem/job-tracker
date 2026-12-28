# Job Tracker

REST API на Go для учёта откликов на вакансии: хранит компанию, позицию, ссылку на вакансию, зарплатную вилку и статус отклика.

## Стек

- Go 1.26 (`net/http`, `log/slog`)
- PostgreSQL 15 (`github.com/jackc/pgx/v5`, `pgxpool`)
- Миграции `github.com/pressly/goose/v3` (встроены через `embed.FS`, применяются автоматически при старте)
- Конфигурация из переменных окружения (`github.com/joho/godotenv`)
- Docker Compose для локальной базы данных

## Структура проекта

```text
cmd/job-tracker/       точка входа, сборка зависимостей, graceful shutdown
internal/
  config/              чтение переменных окружения и .env
  database/            подключение к PostgreSQL (pgxpool) и запуск миграций goose
  handler/             HTTP-хендлеры, DTO и конвертеры DTO <-> model
  logger/              настройка slog (text для debug, JSON для остальных уровней)
  middleware/          логирование HTTP-запросов и перехват паник (recover)
  model/               доменные структуры, статусы и sentinel-ошибки
  repository/          работа с PostgreSQL, record и конвертеры record -> model
  service/             бизнес-логика и валидация
migrations/            SQL-миграции goose и embed.go
```

## Быстрый запуск

### 1. Создайте `.env`

**PowerShell:**
```powershell
Copy-Item .env.example .env
```

**Bash:**
```bash
cp .env.example .env
```

### 2. Поднимите PostgreSQL

```bash
docker compose up -d
docker compose ps
```

Дождитесь статуса `healthy` у контейнера `job_tracker_postgres`.

### 3. Запустите сервис

```bash
go run ./cmd/job-tracker
```

При старте приложение автоматически применит новые миграции из `migrations/` через `goose`.

### 4. Остановка

Нажмите `Ctrl+C` (или отправьте `SIGTERM`): сервер завершит текущие запросы (таймаут 10 секунд) и закроет пул соединений с БД.

## Переменные окружения

| Переменная | Обязательна | По умолчанию | Описание |
|---|---|---|---|
| `SERVER_PORT` | нет | `8080` | Порт HTTP-сервера |
| `LOG_LEVEL` | нет | `info` | Уровень логов (`debug`, `info`, `warn`, `error`); при `debug` используется текстовый формат, иначе JSON |
| `POSTGRES_DB` | нет (для Compose) | `job_tracker` | Имя базы данных в Docker Compose |
| `POSTGRES_USER` | нет (для Compose) | `jobuser` | Пользователь PostgreSQL в Docker Compose |
| `POSTGRES_PASSWORD` | нет (для Compose) | `jobpass` | Пароль PostgreSQL в Docker Compose |
| `POSTGRES_PORT` | нет (для Compose) | `5432` | Порт PostgreSQL на хосте |
| `DATABASE_URL` | да | — | Строка подключения PostgreSQL для сервиса |

## Ручной откат миграций

Обычно миграции накатываются автоматически при запуске сервиса. Если нужно откатить последнюю миграцию вручную:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir migrations postgres "$DATABASE_URL" status
goose -dir migrations postgres "$DATABASE_URL" down
```

## API

### Эндпоинты

| Метод | Путь | Описание | Успешный статус |
|---|---|---|---|
| `POST` | `/applications` | Создать отклик | `201 Created` |
| `GET` | `/applications` | Получить список откликов | `200 OK` |
| `GET` | `/applications/{id}` | Получить отклик по ID | `200 OK` |
| `PATCH` | `/applications/{id}` | Частично обновить отклик | `200 OK` |
| `PUT` | `/applications/{id}` | Обновить отклик | `200 OK` |
| `DELETE` | `/applications/{id}` | Удалить отклик | `204 No Content` |

### Статусы отклика

- `applied` (значение по умолчанию при создании, если не передано)
- `screening`
- `technical`
- `final`
- `offer`
- `rejected`

### Формат ошибок

Все ошибки возвращаются в JSON:

```json
{
  "error": "application not found"
}
```

- `400 Bad Request` — некорректный ID, невалидный JSON или ошибка валидации (`company`/`position` пустые, неизвестный `status`, отрицательная зарплата, `salary_max < salary_min`)
- `404 Not Found` — отклик с таким `id` не найден
- `500 Internal Server Error` — внутренняя ошибка сервера

## Примеры запросов

### Создать отклик

```bash
curl -i -X POST http://localhost:8080/applications \
  -H "Content-Type: application/json" \
  -d '{
    "company": "Acme",
    "position": "Go Developer",
    "vacancy_url": "https://example.com/jobs/1",
    "salary_min": 200000,
    "salary_max": 300000,
    "status": "applied"
  }'
```

Ответ (`201 Created`):

```json
{
  "id": 1,
  "company": "Acme",
  "position": "Go Developer",
  "vacancy_url": "https://example.com/jobs/1",
  "salary_min": 200000,
  "salary_max": 300000,
  "status": "applied",
  "created_at": "2026-12-29T01:00:00Z",
  "updated_at": "2026-12-29T01:00:00Z"
}
```

### Получить список откликов

```bash
curl -i http://localhost:8080/applications
```

Ответ (`200 OK`): JSON-массив откликов (для пустой таблицы — `[]`).

### Получить отклик по ID

```bash
curl -i http://localhost:8080/applications/1
```

### Обновить отклик

```bash
curl -i -X PATCH http://localhost:8080/applications/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "screening",
    "salary_max": 350000
  }'
```

### Удалить отклик

```bash
curl -i -X DELETE http://localhost:8080/applications/1
```

Ответ: `204 No Content`.
