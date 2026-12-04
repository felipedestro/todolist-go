.PHONY: help run migrate

help:
	@echo "Comandos disponíveis:"
	@echo "  make run      - Inicia a API"
	@echo "  make migrate  - Executa as migrations"

run:
	go run .

migrate:
	go run ./cmd/migrate