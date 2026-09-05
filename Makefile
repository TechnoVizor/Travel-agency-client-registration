.PHONY: up down build logs seed be be-admin fe fe-install test test-fe test-all tidy

## Docker
up:            ## Start the whole stack
	docker compose up --build

down:          ## Stop the stack
	docker compose down

build:         ## Build all images
	docker compose build

logs:          ## Tail service logs
	docker compose logs -f

seed:          ## Re-run the API seed (idempotent) inside the running api container
	docker compose exec api /app/api --seed-only

## Backend (local Go)
be:            ## Run the REST API locally
	cd backend && go run ./cmd/api

be-admin:      ## Run the GoAdmin panel locally
	cd backend && go run ./cmd/admin

test:          ## Backend: vet + unit tests
	cd backend && go vet ./... && go test ./...

test-fe:       ## Frontend: lint + production build
	cd frontend && npm run lint && npm run build

test-all: test test-fe  ## Run every backend and frontend check

tidy:          ## go mod tidy
	cd backend && go mod tidy

## Frontend (local Node)
fe-install:    ## Install frontend deps
	cd frontend && npm install

fe:            ## Run the Next.js dev server
	cd frontend && npm run dev
