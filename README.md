# Medicine Schedule API

REST API на Go для управления расписаниями приёма лекарств.

## Стек технологий

- Go
- Gin
- PostgreSQL
- pgx
- golang-migrate
- Docker и Docker Compose

## Запуск

Для запуска необходимы Docker и Docker Compose.

```bash
docker compose up --build
```

После запуска API будет доступно по адресу `http://localhost:5050`.

Миграции базы данных применяются автоматически при запуске Docker Compose.

## API

| Метод | Endpoint | Описание |
|---|---|---|
| POST | `/schedule` | Создать расписание приёма лекарства |
| GET | `/schedules?user_id=1` | Получить список ID расписаний пользователя |
| GET | `/schedule?user_id=1&schedule_id=1` | Получить расписание и график приёмов на сегодня |
| GET | `/next_takings?user_id=1` | Получить ближайшие приёмы лекарств |

## Пример создания расписания

POST `/schedule`

Тело запроса:

```json
{
  "user_id": 1,
  "medication_name": "Парацетамол",
  "interval_minutes": 240,
  "duration_days": 7
}
```

Поле `duration_days` может быть `null` для постоянного приёма лекарства.