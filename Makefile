# Backend dev commands, run from the repo root. Pick the app with APP=<name>.
APP ?= warehouse
DIR := apps/$(APP)-api
ENV := set -a && . ./.env && set +a &&
AIR_VERSION := v1.65.1
SETUP_ARGS_warehouse := --company-name Yuli --location-code GDG --location-name "Gudang Utama" --owner-name Owner --owner-username owner

ifeq ($(wildcard $(DIR)/.env.example),)
$(error $(DIR) does not exist)
endif

.DEFAULT_GOAL := help
.PHONY: help tools init dev run worker migrate status setup test

help:
	@echo "make <target> [APP=warehouse]"
	@echo "  tools    install air $(AIR_VERSION)"
	@echo "  init     create .env and the local JWT key if missing"
	@echo "  dev      run the API with hot reload"
	@echo "  run      run the API once"
	@echo "  worker   run the outbox relay and event consumers"
	@echo "  migrate  apply migrations"
	@echo "  status   show migration status"
	@echo "  setup    initial company, location, and owner"
	@echo "  test     test the app and go-core"

tools:
	go install github.com/air-verse/air@$(AIR_VERSION)

init: $(DIR)/.env $(DIR)/.secrets/jwt.pem

$(DIR)/.env:
	cp $(DIR)/.env.example $@

$(DIR)/.secrets/jwt.pem:
	mkdir -p $(@D) && openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out $@

dev: init
	cd $(DIR) && $(ENV) air

run: init
	cd $(DIR) && $(ENV) go run ./cmd/api

worker: init
	cd $(DIR) && $(ENV) go run ./cmd/worker

migrate: init
	cd $(DIR) && $(ENV) go run ./cmd/migrate up

status: init
	cd $(DIR) && $(ENV) go run ./cmd/migrate status

setup: init
	cd $(DIR) && $(ENV) go run ./cmd/setup $(SETUP_ARGS_$(APP))

test:
	go test ./$(DIR)/... ./packages/go-core/...
