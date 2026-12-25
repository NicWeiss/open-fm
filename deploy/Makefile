SHELL=/bin/sh

VERSION=1.1.0

help:  ## Помощь
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

start: ## Запуск проекта (в фоне)
	@export VERSION=$(VERSION) && docker-compose -f docker-compose.yml pull && docker-compose -f docker-compose.yml down && docker-compose -f docker-compose.yml up -d

stop: ## Остановка проекта
	@export VERSION=$(VERSION) && docker-compose -f docker-compose.yml down

ps:
	@export VERSION=$(VERSION) && docker-compose -f docker-compose.yml ps

log:  ## Лог бэкэнда
	@docker logs -f --tail=100 prod_openfm_backend
