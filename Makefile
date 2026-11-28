# Load variables from .env (if present) and export them to every command.
# Note: a literal "$" inside .env values must be written as "$$".
ifneq (,$(wildcard .env))
include .env
export
endif

PROTOC = protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative
PROTOS = auth location dispatch driver

.PHONY: help infra infra-down proto migrate migrate-auth migrate-dispatch \
	auth gateway location dispatch driverstate

help:
	@echo "Available commands:"
	@echo "  make infra        - Start Redis, Postgres, and Kafka containers"
	@echo "  make infra-down   - Stop the infra containers"
	@echo "  make proto        - Generate Go gRPC code from proto files"
	@echo "  make migrate      - Run goose migrations for auth and dispatch DBs"
	@echo "  make auth         - Run Auth Service (:50053)"
	@echo "  make gateway      - Run API Gateway Service (:8080)"
	@echo "  make location     - Run Location Service (:50051)"
	@echo "  make dispatch     - Run Dispatch Service (:50052)"
	@echo "  make driverstate  - Run Driver State Service (:8081)"

infra:
	docker compose up -d postgres redis kafka

infra-down:
	docker compose stop postgres redis kafka

proto:
	@for p in $(PROTOS); do \
		echo "protoc proto/$$p/$$p.proto"; \
		$(PROTOC) proto/$$p/$$p.proto || exit 1; \
	done

migrate: migrate-auth migrate-dispatch

migrate-auth:
	goose -dir internal/auth/repository/migrations postgres "$(AUTH_POSTGRES_DSN)" up

migrate-dispatch:
	goose -dir internal/dispatch/repository/migrations postgres "$(DISPATCH_POSTGRES_DSN)" up

gateway:
	go run ./cmd/gateway

location:
	go run ./cmd/location

auth:
	POSTGRES_DSN="$(AUTH_POSTGRES_DSN)" go run ./cmd/auth

dispatch:
	POSTGRES_DSN="$(DISPATCH_POSTGRES_DSN)" go run ./cmd/dispatch

driverstate:
	POSTGRES_DSN="$(DRIVER_POSTGRES_DSN)" go run ./cmd/driverstate
