.PHONY: all build run clean deps dev test help docker-build docker-run docker-stop docker-clean

# Binary name
BINARY_NAME=dvga
IMAGE_NAME=dvga-gophermart
IMAGE_TAG=latest

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOMOD=$(GOCMD) mod
GOCLEAN=$(GOCMD) clean

# Container runtime (nerdctl for Rancher, fallback to docker)
CONTAINER_RUNTIME := $(shell command -v nerdctl 2> /dev/null || echo docker)
COMPOSE_RUNTIME := $(shell command -v nerdctl 2> /dev/null && echo "nerdctl compose" || echo "docker compose")

# Build flags
LDFLAGS=-ldflags "-s -w"

all: deps build

## deps: Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

## build: Build the application binary
build:
	CGO_ENABLED=1 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) .

## run: Run the application
run:
	$(GORUN) main.go

## dev: Run with auto-reload (requires air)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/air-verse/air@latest)
	air

## clean: Clean build artifacts and database
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f gophermart.db
	rm -rf uploads/*

## reset-db: Delete and recreate the database
reset-db:
	rm -f gophermart.db
	@echo "Database will be recreated on next run"

# ============ Docker/nerdctl targets ============

## docker-build: Build the Docker image
docker-build:
	$(CONTAINER_RUNTIME) build -t $(IMAGE_NAME):$(IMAGE_TAG) .

## docker-run: Run the container
docker-run:
	$(CONTAINER_RUNTIME) run -d --name $(IMAGE_NAME) -p 8080:8080 $(IMAGE_NAME):$(IMAGE_TAG)

## docker-stop: Stop and remove the container
docker-stop:
	$(CONTAINER_RUNTIME) stop $(IMAGE_NAME) || true
	$(CONTAINER_RUNTIME) rm $(IMAGE_NAME) || true

## docker-logs: View container logs
docker-logs:
	$(CONTAINER_RUNTIME) logs -f $(IMAGE_NAME)

## docker-shell: Open a shell in the running container
docker-shell:
	$(CONTAINER_RUNTIME) exec -it $(IMAGE_NAME) /bin/sh

## docker-clean: Remove image and containers
docker-clean: docker-stop
	$(CONTAINER_RUNTIME) rmi $(IMAGE_NAME):$(IMAGE_TAG) || true

## compose-up: Start with docker-compose/nerdctl compose
compose-up:
	$(COMPOSE_RUNTIME) up -d --build

## compose-down: Stop docker-compose/nerdctl compose
compose-down:
	$(COMPOSE_RUNTIME) down

## compose-logs: View compose logs
compose-logs:
	$(COMPOSE_RUNTIME) logs -f

## help: Show this help message
help:
	@echo "DVGA - Damn Vulnerable Go Application"
	@echo ""
	@echo "Container runtime: $(CONTAINER_RUNTIME)"
	@echo "Compose runtime: $(COMPOSE_RUNTIME)"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /'
