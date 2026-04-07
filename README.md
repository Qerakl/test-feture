# Task Service

Сервис для управления задачами с HTTP API на Go. Поддерживается **периодичность**: при создании задачи можно задать правило повторения; сервис **материализует** отдельные строки задач в БД на фиксированный горизонт и позволяет **догенерировать** вхождения до указанной даты.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если PostgreSQL уже инициализировался со **старой** схемой (до появления миграции `0002_recurrence.up.sql`), пересоздайте volume:

```bash
docker compose down -v
docker compose up --build
```

В `docker-compose` смонтирована вся папка `migrations/` в `docker-entrypoint-initdb.d`; SQL выполняется **только при первом создании** пустого data volume.

## Swagger

- UI: http://localhost:8080/swagger/
- OpenAPI JSON: http://localhost:8080/swagger/openapi.json

## API

Базовый префикс: `/api/v1`.

### Задачи

| Метод | Путь | Описание |
|--------|------|----------|
| POST | `/tasks` | Создать задачу (опционально с периодичностью) |
| GET | `/tasks` | Список задач |
| GET | `/tasks/{id}` | Задача по ID |
| PUT | `/tasks/{id}` | Обновить задачу |
| DELETE | `/tasks/{id}` | Удалить задачу |

### Периодичность

| Метод | Путь | Описание |
|--------|------|----------|
| GET | `/recurrence-rules` | Список правил периодичности |
| POST | `/recurrence-rules/{id}/materialize` | Создать **отсутствующие** задачи по правилу до даты `until` |

### Создание задачи с периодичностью

Тело запроса — как раньше, плюс опционально:

- `scheduled_at` — опорный момент времени (RFC3339, UTC). От него берётся **дата** и **время суток** для каждого вхождения. Если не указан — используется время создания на сервере.
- `recurrence` — настройки повторения (см. ниже).

Если **`recurrence` нет** — ответ `201` как раньше: **один** объект задачи.

Если **`recurrence` есть** — ответ `201`:

```json
{
  "recurrence_rule_id": 1,
  "tasks": [ { ... }, ... ]
}
```

#### Виды `recurrence.kind`

1. **`daily`** — каждый *n*-й день от опорной даты.  
   Поле: `every_n_days` (≥ 1; если не указано — **1**).

2. **`monthly`** — фиксированное **число месяца** (1–30). Месяцы, где такого числа нет (например, 30 февраля), **пропускаются**.

3. **`specific_dates`** — только перечисленные даты `dates` в формате `YYYY-MM-DD`.

4. **`day_parity`** — все дни месяца с **чётным** или **нечётным** числом (`parity`: `even` / `odd`). Учитывается **день месяца в UTC**.

### Горизонт материализации

При **первом** создании с `recurrence` автоматически создаются задачи на **90 дней** вперёд от опорной даты (включительно по логике расчёта вхождений).

Чтобы получить задачи на более поздний период, вызовите:

```http
POST /api/v1/recurrence-rules/{id}/materialize
Content-Type: application/json

{"until": "2026-12-31"}
```

Дата `until` — **календарный день в UTC**; учитываются вхождения до конца этого дня. Уже существующие для правила пары `(recurrence_rule_id, scheduled_at)` не дублируются (уникальный индекс в БД).

## Примеры `curl`

Обычная задача с дедлайном:

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Разовая","description":"","status":"new","scheduled_at":"2026-04-10T09:00:00Z"}'
```

Ежедневно каждые 2 дня:

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title":"Обзвон",
    "description":"",
    "status":"new",
    "scheduled_at":"2026-04-07T08:00:00Z",
    "recurrence":{"kind":"daily","every_n_days":2}
  }'
```

Каждое 15-е число:

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Отчёт","description":"","status":"new","recurrence":{"kind":"monthly","day_of_month":15}}'
```

Чётные числа месяца (UTC):

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Инвентаризация","description":"","status":"new","recurrence":{"kind":"day_parity","parity":"even"}}'
```

## Допущения и ограничения (для ревью тестового)

- Все расчёты дат ведутся в **UTC**. Отдельный часовой пояс пользователя не моделируется.
- Для **`monthly`** допустимы только дни **1–30** по ТЗ; 31-е намеренно не поддерживается.
- Правило хранится в таблице `recurrence_rules`; каждая конкретная дата — отдельная строка в `tasks` с `recurrence_rule_id` и `scheduled_at`.
- Редактирование правила через API не реализовано (MVP): меняются только обычные поля задачи через `PUT /tasks/{id}`.
- Удаление задачи не удаляет правило; повторная материализация может снова создать пропущенные даты, если они входят в диапазон.

## Тесты

```bash
go test ./...
```
