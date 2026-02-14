.PHONY: help build run test clean docker-build docker-up docker-down docker-logs migrate

# Переменные
APP_NAME=f1-analytics
DOCKER_COMPOSE=docker-compose
GO=go

# Цвета для вывода
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

help: ## Показать справку по командам
	@echo "$(GREEN)Доступные команды:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

build: ## Собрать приложение локально
	@echo "$(GREEN)Сборка приложения...$(NC)"
	$(GO) build -o bin/$(APP_NAME) ./cmd/bot/main.go
	@echo "$(GREEN)Готово! Исполняемый файл: bin/$(APP_NAME)$(NC)"

run: ## Запустить приложение локально
	@echo "$(GREEN)Запуск приложения...$(NC)"
	$(GO) run ./cmd/bot/main.go

test: ## Запустить тесты
	@echo "$(GREEN)Запуск тестов...$(NC)"
	$(GO) test -v ./...

clean: ## Очистить собранные файлы
	@echo "$(GREEN)Очистка...$(NC)"
	rm -rf bin/
	$(GO) clean

deps: ## Установить зависимости
	@echo "$(GREEN)Установка зависимостей...$(NC)"
	$(GO) mod download
	$(GO) mod tidy

docker-build: ## Собрать Docker образ
	@echo "$(GREEN)Сборка Docker образа...$(NC)"
	$(DOCKER_COMPOSE) build

docker-up: ## Запустить приложение в Docker
	@echo "$(GREEN)Запуск Docker контейнеров...$(NC)"
	$(DOCKER_COMPOSE) up -d

docker-down: ## Остановить Docker контейнеры
	@echo "$(GREEN)Остановка Docker контейнеров...$(NC)"
	$(DOCKER_COMPOSE) down

docker-restart: docker-down docker-up ## Перезапустить Docker контейнеры

docker-logs: ## Показать логи Docker контейнеров
	$(DOCKER_COMPOSE) logs -f app

docker-rebuild: ## Пересобрать и перезапустить Docker контейнеры
	@echo "$(GREEN)Пересборка и перезапуск...$(NC)"
	$(DOCKER_COMPOSE) up -d --build

migrate: ## Запустить миграции вручную
	@echo "$(GREEN)Запуск миграций...$(NC)"
	$(GO) run ./migrations/auto.go

dev: ## Запустить в режиме разработки (с автоперезагрузкой, требует air)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "$(YELLOW)air не установлен. Установите: go install github.com/cosmtrek/air@latest$(NC)"; \
		$(GO) run ./cmd/bot/main.go; \
	fi

lint: ## Запустить линтер
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint не установлен. Установите: https://golangci-lint.run/$(NC)"; \
	fi

fmt: ## Форматировать код
	@echo "$(GREEN)Форматирование кода...$(NC)"
	$(GO) fmt ./...

.DEFAULT_GOAL := help

