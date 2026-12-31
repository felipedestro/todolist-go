.PHONY: help run migrate

help:
	@echo "Comandos disponíveis:"
	@echo "  make run      - Inicia a API"
	@echo "  make dev      - Inicia em modo de desenvolvimento"
	@echo "  make migrate  - Executa as migrations"
	@echo "  make docker-start - Inicia os containers do Docker"
	@echo "  make docker-stop  - Para os containers do Docker"

run:
	go run .

dev:
	air

migrate:
	go run ./cmd/migrate

docker-start:
	docker compose up -d

docker-stop:
	docker compose down
