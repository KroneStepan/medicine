include .env

service-run:
	@go run cmd/api/main.go

lint:
	@golangci-lint run ./...

migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create name=init"; \
		exit 1;\
	fi; \
	docker compose run --rm app-golang-migrate \
	create \
	-ext sql \
	-dir /migrations \
	-seq \
	"$(name)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm app-golang-migrate \
	-path /migrations \
	-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@app-postgres:5432/${POSTGRES_DB}?sslmode=disable \
	"$(action)"