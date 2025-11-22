# Variables
IMAGE_NAME ?= ai-workshop-app
CONTAINER_NAME ?= ai-workshop-container
PORT ?= 8080
FIREBASE_SERVICE_ACCOUNT ?= ./firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID ?= workshop-2024
ADMIN_PASSWORD ?= 1712
JWT_SECRET ?= etgw4vgfddbg
FIREBASE_PROJECT_ID ?= ai-workshop

# Load environment variables from .env file if it exists
-include .env
export

.PHONY: help install-frontend install-backend dev-frontend dev-backend build-frontend build-backend run-backend clean
.PHONY: docker-build docker-run docker-stop docker-rm docker-logs docker-shell docker-clean docker-rebuild
.PHONY: docker-compose-build docker-compose-up docker-compose-down

# Default target
help:
	@echo "Available targets:"
	@echo "  Development:"
	@echo "    make install-frontend    - Install frontend dependencies"
	@echo "    make install-backend     - Install backend dependencies"
	@echo "    make dev-frontend        - Run frontend in development mode"
	@echo "    make dev-backend         - Run backend in development mode"
	@echo "    make build-frontend      - Build frontend for production"
	@echo "    make build-backend       - Build backend binary"
	@echo "    make run-backend         - Run backend binary"
	@echo "    make clean               - Clean build artifacts"
	@echo ""
	@echo "  Docker (without docker-compose):"
	@echo "    make docker-build        - Build Docker image"
	@echo "    make docker-run          - Build and run Docker container"
	@echo "    make docker-stop         - Stop Docker container"
	@echo "    make docker-rm           - Stop and remove Docker container"
	@echo "    make docker-logs         - Show container logs"
	@echo "    make docker-shell        - Open shell in container"
	@echo "    make docker-clean        - Remove container and image"
	@echo "    make docker-rebuild      - Rebuild and restart container"
	@echo ""
	@echo "  Docker Compose (backward compatibility):"
	@echo "    make docker-compose-build - Build with docker-compose"
	@echo "    make docker-compose-up    - Run with docker-compose"
	@echo "    make docker-compose-down  - Stop with docker-compose"

# Frontend and Backend Development
install-frontend:
	npm install

install-backend:
	cd backend && go mod download

dev-frontend:
	npm run dev

dev-backend:
	cd backend && go run main.go

build-frontend:
	npm run build

build-backend:
	cd backend && go build -o main .

run-backend: build-backend
	cd backend && ./main

clean:
	rm -rf node_modules dist backend/main

# Docker commands (without docker-compose)
docker-build:
	@echo "Building Docker image: $(IMAGE_NAME)"
	docker build -t $(IMAGE_NAME) .

docker-run: docker-build
	@echo "Running Docker container: $(CONTAINER_NAME)"
	@echo "Note: Ensure firebase-service-account.json exists in the project root"
	docker run -d \
		--name $(CONTAINER_NAME) \
		-p $(PORT):8080 \
		-e FIREBASE_SERVICE_ACCOUNT=/app/firebase-service-account.json \
		-e FIRESTORE_SUBCOLLECTION_ID=$(FIRESTORE_SUBCOLLECTION_ID) \
		-e ADMIN_PASSWORD=$(ADMIN_PASSWORD) \
		-e JWT_SECRET=$(JWT_SECRET) \
		-e PORT=8080 \
		-e FIREBASE_PROJECT_ID=$(FIREBASE_PROJECT_ID) \
		-e ENV=production \
		-v "$(CURDIR)/firebase-service-account.json:/app/firebase-service-account.json:ro" \
		--restart unless-stopped \
		$(IMAGE_NAME)

docker-stop:
	@echo "Stopping Docker container: $(CONTAINER_NAME)"
	-docker stop $(CONTAINER_NAME)

docker-rm: docker-stop
	@echo "Removing Docker container: $(CONTAINER_NAME)"
	-docker rm $(CONTAINER_NAME)

docker-logs:
	@echo "Showing logs for container: $(CONTAINER_NAME)"
	docker logs -f $(CONTAINER_NAME)

docker-shell:
	@echo "Opening shell in container: $(CONTAINER_NAME)"
	docker exec -it $(CONTAINER_NAME) /bin/sh

docker-clean: docker-rm
	@echo "Removing Docker image: $(IMAGE_NAME)"
	-docker rmi $(IMAGE_NAME)

docker-rebuild: docker-rm docker-build docker-run

# Docker Compose commands (for backward compatibility)
docker-compose-build:
	docker-compose build

docker-compose-up:
	docker-compose up

docker-compose-down:
	docker-compose down
