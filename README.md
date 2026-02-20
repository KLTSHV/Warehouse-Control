# WarehouseControl — CRUD склада с историей и ролями 
Мини-система учёта товаров на складе:
- CRUD товаров (`POST/GET/PUT/DELETE /items`)
- История изменений **в БД через триггеры** 
- Роли и доступ через JWT:
  - `admin` — полный доступ
  - `manager` — просмотр + создание/редактирование
  - `viewer` — только просмотр + история
- Простой UI: логин по роли, список товаров, добавление/редактирование/удаление (по правам), просмотр истории, экспорт истории в CSV
- Миграции запускаются через `migrate/migrate` **в Docker**, без установки на хост

---

## Требования

- Go 1.22+
- Docker + Docker Compose
- (опционально) `psql` локально не нужен — есть `make psql`

---

## Быстрый старт (с нуля)

```bash
cp .env.example .env
go mod tidy
make reset
make run

Открыть UI:
	•	http://localhost:8080/

⸻

Конфигурация (.env)

В .env должны быть:
	•	DATABASE_URL — строка подключения для Go приложения (запускается на хосте)
	•	DATABASE_URL_DOCKER — строка подключения для миграций (migrate запускается в контейнере и ходит к db:5432)
	•	JWT_SECRET — ключ подписи JWT
	•	POSTGRES_* — параметры Postgres контейнера

Пример .env:

PORT=8080
DEBUG=true
JWT_SECRET=change_me

POSTGRES_USER=warehouse
POSTGRES_PASSWORD=warehouse
POSTGRES_DB=warehouse
POSTGRES_PORT=55433

DATABASE_URL=postgres://warehouse:warehouse@localhost:55433/warehouse?sslmode=disable
DATABASE_URL_DOCKER=postgres://warehouse:warehouse@db:5432/warehouse?sslmode=disable

Если порт занят — поменяй POSTGRES_PORT (например на 55434) и обнови DATABASE_URL.

⸻

Команды Makefile
	•	make run — полный запуск: поднимает Postgres, ждёт healthcheck, применяет миграции, запускает API
	•	make reset — удалить контейнер и volume (удалит данные)
	•	make logs — логи Postgres
	•	make psql — подключиться к Postgres внутри контейнера
	•	make migrate-up / make migrate-down — применить / откатить миграции

Типичный цикл:

make reset
make run


⸻

Как работает история изменений (audit)

История пишется триггером PostgreSQL в таблицу item_history при:
	•	INSERT / UPDATE / DELETE в items

Чтобы триггер знал, кто сделал изменение, приложение перед DML в транзакции выполняет:

SELECT set_config('app.actor', '<name>(<role>)', true);

Триггер читает actor так:

current_setting('app.actor', true)

Это намеренный антипаттерн

⸻

API

Логин (получить JWT)

POST /auth/login

{ "name": "ivan", "role": "manager" }

Ответ:

{ "token": "...", "role": "manager", "name": "ivan" }

JWT нужно отправлять с каждым запросом:
Authorization: Bearer <token>

CRUD items
	•	GET /items
	•	POST /items
	•	PUT /items/{id}
	•	DELETE /items/{id}

Payload:

{
  "sku": "SKU-001",
  "name": "Paper A4",
  "quantity": 10,
  "location": "A-1",
  "price_cents": 399
}

История по товару
	•	GET /items/{id}/history?from=&to=&actor=&action=
	•	GET /items/{id}/history.csv?from=&to=&actor=&action=

Фильтры:
	•	from, to — ISO8601 timestamps (2026-02-11T10:00:00Z)
	•	actor — строка actor (ivan(manager))
	•	action — INSERT|UPDATE|DELETE

⸻

UI

Открой /:
	•	выбери роль и имя → Login
	•	смотри список товаров
	•	добавляй/редактируй/удаляй (если роль позволяет)
	•	смотри историю выбранного товара + экспорт в CSV

