.PHONY: help build up down logs test clean dev-setup

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all Docker images
	@./scripts/build-all.sh

up: ## Start all services
	@docker-compose up -d
	@./scripts/wait-for-services.sh

down: ## Stop all services
	@docker-compose down

logs: ## View logs (use SERVICE=name for specific service)
	@./scripts/logs.sh $(SERVICE)

health: ## Check health of all services
	@./scripts/check-health.sh

metrics: ## View current metrics
	@./scripts/view-metrics.sh

test-ws: ## Test WebSocket connection (use SYMBOL=name for specific symbol)
	@./scripts/test-websocket.sh $(SYMBOL)

test-load: ## Run load test (use TEST_TYPE=websocket|api|spike|stress|all)
	@./scripts/run-load-test.sh $(TEST_TYPE)

clean: ## Clean up Docker resources
	@./scripts/cleanup.sh

dev-setup: ## Setup development environment
	@./scripts/dev-setup.sh

restart: down up ## Restart all services

rebuild: ## Rebuild and restart all services
	@docker-compose up -d --build

ps: ## Show running services
	@docker-compose ps

exec-ws: ## Execute shell in ws-gateway
	@docker-compose exec ws-gateway sh

exec-api: ## Execute shell in api-control
	@docker-compose exec api-control sh

grafana: ## Open Grafana in browser
	@open http://localhost:3001 || xdg-open http://localhost:3001

prometheus: ## Open Prometheus in browser
	@open http://localhost:9090 || xdg-open http://localhost:9090

kafka-ui: ## Open Kafka UI in browser
	@open http://localhost:8081 || xdg-open http://localhost:8081

