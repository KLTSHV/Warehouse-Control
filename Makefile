APP_PKG=./cmd/api

ifneq (,$(wildcard .env))
	include .env
	export
endif

.PHONY: up down logs reset wait-db run migrate-up migrate-down psql

up:
	docker compose up -d
	@echo "Postgres is starting..."

down:
	docker compose down

logs:
	docker compose logs -f db

reset:
	docker compose down -v

wait-db:
	@echo "Waiting for Postgres to become healthy..."
	@bash -c ' \
		for i in $$(seq 1 80); do \
			status=$$(docker inspect --format="{{json .State.Health.Status}}" warehousecontrol-db 2>/dev/null | tr -d \"); \
			if [ "$$status" = "healthy" ]; then echo "Postgres is healthy"; exit 0; fi; \
			sleep 1; \
		done; \
		echo "Timeout waiting for Postgres health"; \
		docker compose logs db; \
		exit 1; \
	'

migrate-up: wait-db
	docker run --rm \
	  --network warehouse-control_default \
	  -v "$$PWD/migrations:/migrations" \
	  migrate/migrate \
	  -path /migrations \
	  -database "$$DATABASE_URL_DOCKER" up

migrate-down: wait-db
	docker run --rm \
	  --network warehouse-control_default \
	  -v "$$PWD/migrations:/migrations" \
	  migrate/migrate \
	  -path /migrations \
	  -database "$$DATABASE_URL_DOCKER" down 1
psql: wait-db
	docker compose exec db psql -U $${POSTGRES_USER} -d $${POSTGRES_DB}

run: up wait-db migrate-up
	go run $(APP_PKG)