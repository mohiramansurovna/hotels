-include .env
export

DB_URL ?= postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable
MIGRATIONS_DIR := migrations
GOOSE := goose -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)"

.PHONY: migration-create migration-up migration-down migration-status

## make migration-create name=create_users
migration-create:
	@if [ -z "$(name)" ]; then echo "usage: make migration-create name=create_users"; exit 1; fi
	goose -dir $(MIGRATIONS_DIR) create $(name) sql

## apply all pending migrations
migration-up:
	$(GOOSE) up

## roll back the last migration
migration-down:
	$(GOOSE) down

## show which migrations are applied
migration-status:
	$(GOOSE) status