SHELL := /bin/sh

CONTAINER_RUNTIME ?= podman
COMPOSE_FILE ?= infra/compose.yaml

.PHONY: help db-up db-down db-logs db-ps backend-dev frontend-dev dev seed-identity test-backend clean up down backend frontend

.env: .env.example
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		chmod 600 .env; \
		echo "Criado .env a partir de .env.example"; \
	fi

define compose_run
@if [ "$(CONTAINER_RUNTIME)" = "podman" ]; then \
	if podman compose version >/dev/null 2>&1; then \
		podman compose -f $(COMPOSE_FILE) $(1); \
	elif command -v podman-compose >/dev/null 2>&1; then \
		podman-compose -f $(COMPOSE_FILE) $(1); \
	else \
		echo "Erro: 'podman compose' e 'podman-compose' nao estao disponiveis."; \
		exit 1; \
	fi; \
elif [ "$(CONTAINER_RUNTIME)" = "docker" ]; then \
	docker compose -f $(COMPOSE_FILE) $(1); \
else \
	echo "Erro: CONTAINER_RUNTIME invalido ($(CONTAINER_RUNTIME)). Use 'docker' ou 'podman'."; \
	exit 1; \
fi
endef

help:
	@echo "Comandos disponiveis:"
	@echo "  make db-up                 - Sobe PostgreSQL local"
	@echo "  make db-down               - Derruba servicos locais"
	@echo "  make db-logs               - Exibe logs do PostgreSQL"
	@echo "  make db-ps                 - Lista containers do Compose"
	@echo "  make backend-dev           - Roda API Go local"
	@echo "  make frontend-dev          - Roda frontend Vite local"
	@echo "  make dev                   - Prepara e inicia backend/frontend"
	@echo "  make seed-identity         - Importa base autorizada (CSV)"
	@echo "  make test-backend          - Executa testes backend"
	@echo "  make clean                 - Limpa artefatos locais"
	@echo ""
	@echo "Runtime:"
	@echo "  make db-up"
	@echo "  CONTAINER_RUNTIME=podman make db-up"
	@echo "  CONTAINER_RUNTIME=docker make db-up"

db-up: .env
	$(call compose_run,up -d postgres)

db-down:
	$(call compose_run,down)

db-logs:
	$(call compose_run,logs -f postgres)

db-ps:
	$(call compose_run,ps)

backend-dev: .env
	cd backend && go run ./cmd/api

frontend-dev: .env
	cd frontend && npm run dev

dev: .env
	go run dev.go


seed-identity: .env
	cd backend && go run ./cmd/seed_identity -file seeds/member_identity_records.example.csv

test-backend:
	cd backend && go test ./...

clean:
	rm -rf frontend/dist backend/bin coverage

# Aliases de compatibilidade
up: db-up
down: db-down
backend: backend-dev
frontend: frontend-dev
