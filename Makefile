.PHONY: help dev dev-backend dev-frontend build test lint docker-build docker-up docker-down

help:
	@echo "Kakeibo — Monorepo (Go backend + Next.js frontend)"
	@echo ""
	@echo "Development (local, no Docker):"
	@echo "  make dev              - Start both backend and frontend in parallel"
	@echo "  make dev-backend      - Start backend only (USE_INMEMORY=true)"
	@echo "  make dev-frontend     - Start Next.js dev server only"
	@echo ""
	@echo "Build & Test:"
	@echo "  make build            - Production build (backend binary + Next.js)"
	@echo "  make test             - Run all tests (backend + frontend)"
	@echo "  make lint             - Lint backend + frontend"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build     - Build Docker images (no start)"
	@echo "  make docker-up        - docker compose up --build"
	@echo "  make docker-down      - docker compose down"
	@echo ""

dev-backend:
	cd backend && USE_INMEMORY=true go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

dev:
	@$(MAKE) -j2 dev-backend dev-frontend

build:
	cd backend && $(MAKE) build
	cd frontend && npm run build

test:
	cd backend && $(MAKE) test
	cd frontend && npm test -- --watchAll=false

lint:
	cd backend && $(MAKE) lint
	cd frontend && npm run lint

docker-build:
	docker compose build

docker-up:
	docker compose up --build

docker-down:
	docker compose down
