SHELL=/bin/sh

DIR=$(shell dirname $(realpath $(lastword $(MAKEFILE_LIST))))
VERSION=$(shell grep -o '^[0-9]\+\.[0-9]\+\.[0-9]\+' CHANGES.log | head -n1)
COMPOSE=docker-compose -f docker/docker-compose.yml
REGISTRY?=harbor.nic-weiss.tech/open-fm

# Colors
Color_Off=\033[0m
Red=\033[1;31m

version:  ## Версия проекта
	@echo $(VERSION)

help:  ## Помощь
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

### Development
build:  ## Сборка проекта
	@$(COMPOSE) build

start: ## Запуск для разработки (фронт с hot reload на :8193)
	@$(COMPOSE) up postgres backend frontend

start_prod: ## Запуск как в проде (nginx со сборкой фронта на :8190)
	@$(COMPOSE) --profile prod up postgres backend frontend_prod

stop: ## Остановка проекта
	@$(COMPOSE) --profile prod down

ps:
	@$(COMPOSE) ps

# Миграции применяются автоматически при старте бэкэнда.
migration_create:  ## Создание новой миграции (make migration_create msg=add_field)
	@[ -z "$(msg)" ] && \
		echo -e '${Red}Добавьте msg${Color_Off}' || \
		(n=$$(ls $(DIR)/backend/src/core/migrations | wc -l); \
		f=$(DIR)/backend/src/core/migrations/$$(printf '%03d' $$((n + 1)))_$(msg).sql; \
		touch $$f && echo $$f)

test:  ## Тесты бэкэнда
	@docker run --rm -v $(DIR)/backend:/app -w /app golang:1.23-alpine go test ./...

frontend_build:  ## Сборка фронта локально
	@cd frontend && npm ci && npm run build

publish:  ## Сборка и публикация образов в harbor
	@[ -z "$(REGISTRY)" ] && echo -e '${Red}Добавьте REGISTRY${Color_Off}' || ( \
		docker build -f ./docker/backend/Dockerfile --target prod -t $(REGISTRY)/backend:$(VERSION) . && \
		docker build -f ./docker/frontend/Dockerfile --target prod -t $(REGISTRY)/frontend:$(VERSION) . && \
		docker push $(REGISTRY)/backend:$(VERSION) && \
		docker push $(REGISTRY)/frontend:$(VERSION))
