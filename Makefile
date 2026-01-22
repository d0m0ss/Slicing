.PHONY: help up down build logs clean migrate test

help: ## Показать справку
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

up: ## Запустить все сервисы (production)
	docker compose up -d --build

up-dev: ## Запустить все сервисы (development с hot reload)
	docker compose -f docker-compose.dev.yml up --build

down: ## Остановить все сервисы
	docker compose down

down-v: ## Остановить и удалить volumes
	docker compose down -v

build: ## Пересобрать все образы
	docker compose build --no-cache

logs: ## Показать логи всех сервисов
	docker compose logs -f

logs-backend: ## Показать логи backend
	docker compose logs -f backend

logs-frontend: ## Показать логи frontend
	docker compose logs -f frontend

logs-db: ## Показать логи БД
	docker compose logs -f db

migrate: ## Запустить миграции
	docker compose run --rm migrate

clean: ## Очистить все (контейнеры, volumes, образы)
	docker compose down -v --rmi all

ps: ## Показать статус сервисов
	docker compose ps

restart: ## Перезапустить все сервисы
	docker compose restart

restart-backend: ## Перезапустить backend
	docker compose restart backend

restart-frontend: ## Перезапустить frontend
	docker compose restart frontend

test-backend: ## Запустить тесты backend
	cd backend && go test ./...

install-frontend: ## Установить зависимости frontend
	cd frontend && npm install

dev-frontend: ## Запустить frontend локально (без Docker)
	cd frontend && npm run dev

dev-backend: ## Запустить backend локально (без Docker)
	cd backend && go run ./cmd/app
