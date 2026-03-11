# Variables
DOCKER_IMAGE ?= task-service:latest
DOCKER_COMPOSE_FILE ?= docker/docker-compose.yaml
DOCKERFILE ?= docker/Dockerfile

format_sql:
	find internal/app/adapters/secondary/mysql/sql -name '*.sql' -exec pg_format -i {} +
gen_db:
	sqlc generate;
lint:
	golangci-lint run
lint-fix:
	golangci-lint run --fix
gen_api:
	pushd internal/httpapi; go generate
gen: gen_api gen_db
start:
	mkdir -p bin; go build -o bin/task_service ./cmd/task_service; ./bin/task_service;
test:
	go test -v ./internal/app/application/tests/...
test-integration:
	go test -v ./tests/... -timeout 5m
test-all: test test-integration
docker-build: gen
	docker build -f $(DOCKERFILE) -t $(DOCKER_IMAGE) .
docker-up:
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d
docker-down:
	docker-compose -f $(DOCKER_COMPOSE_FILE) down
docker-down-force:
	docker-compose -f $(DOCKER_COMPOSE_FILE) down --volumes --remove-orphans
docker-logs:
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f
docker-restart: docker-down docker-build docker-up
	@echo "Docker containers restarted"
docker-rebuild: gen docker-down
	docker-compose -f $(DOCKER_COMPOSE_FILE) build --no-cache
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d
	@echo "Docker containers rebuilt from scratch"