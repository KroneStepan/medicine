Medicine Schedule API
REST API на Go для управления расписаниями приёма лекарств.
Стек
Go, Gin
PostgreSQL, pgx
golang-migrate
Docker, Docker Compose
Запуск
Для запуска необходим Docker и Docker Compose.
docker compose up --build
После запуска API будет доступно по адресу http://localhost:5050.

Миграции базы данных применяются автоматически при запуске Docker Compose.
API
МетодEndpointОписание
POST
/schedule
Создать расписание
GET
/schedules?user_id=1
Получить ID расписаний пользователя
GET
/schedule?user_id=1&schedule_id=1
Получить расписание и график приёмов на сегодня
GET
/next_takings?user_id=1
Получить ближайшие приёмы лекарств
Создание расписания
POST /schedule

Тело запроса:
{
  "user_id": 1,
  "medication_name": "Парацетамол",
  "interval_minutes": 240,
  "duration_days": 7
}
duration_days может быть null для постоянного приёма.