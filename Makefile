.PHONY: setup build test verify check-systemd-service check-docker-config docker-build docker-up docker-down docker-logs docker-csctl init status serve serve-host install-service uninstall-service check-changed start-w00 start-w01 check-w00 check-w01

HOST ?= 0.0.0.0
PORT ?= 8080
SERVICE_USER ?= $(shell id -un)
COMPOSE ?= docker compose
CS_TRACKER_IMAGE ?= cs-progress-tracker:local
CS_TRACKER_UID ?= $(shell id -u)
CS_TRACKER_GID ?= $(shell id -g)

setup:
	$(MAKE) -C app setup

build:
	$(MAKE) -C app build

test:
	$(MAKE) -C app test

verify:
	$(MAKE) -C app verify
	bash scripts/checks/docker/compose-config.sh
	bash scripts/checks/systemd/install-systemd-service.sh

check-systemd-service:
	bash scripts/checks/systemd/install-systemd-service.sh

check-docker-config:
	bash scripts/checks/docker/compose-config.sh

docker-build:
	CS_TRACKER_IMAGE=$(CS_TRACKER_IMAGE) $(COMPOSE) build

docker-up:
	CS_TRACKER_IMAGE=$(CS_TRACKER_IMAGE) CS_TRACKER_UID=$(CS_TRACKER_UID) CS_TRACKER_GID=$(CS_TRACKER_GID) CS_TRACKER_HOST=$(HOST) CS_TRACKER_PORT=$(PORT) $(COMPOSE) up --build

docker-down:
	CS_TRACKER_IMAGE=$(CS_TRACKER_IMAGE) CS_TRACKER_UID=$(CS_TRACKER_UID) CS_TRACKER_GID=$(CS_TRACKER_GID) CS_TRACKER_HOST=$(HOST) CS_TRACKER_PORT=$(PORT) $(COMPOSE) down

docker-logs:
	CS_TRACKER_IMAGE=$(CS_TRACKER_IMAGE) $(COMPOSE) logs -f cs-tracker

docker-csctl:
	CS_TRACKER_IMAGE=$(CS_TRACKER_IMAGE) CS_TRACKER_UID=$(CS_TRACKER_UID) CS_TRACKER_GID=$(CS_TRACKER_GID) $(COMPOSE) run --rm cs-tracker $(ARGS)

init: build
	./app/bin/csctl init

status: build
	./app/bin/csctl status

serve: build
	./app/bin/csctl serve --port 8080

serve-host: build
	./app/bin/csctl serve --host 10.0.4.115 --port 8080

install-service:
	sudo scripts/install-systemd-service.sh --host $(HOST) --port $(PORT) --user $(SERVICE_USER)

uninstall-service:
	sudo scripts/install-systemd-service.sh --uninstall

check-changed: build
	./app/bin/csctl check changed --yes

start-w00: build
	./app/bin/csctl module start W00

start-w01: build
	./app/bin/csctl module start W01

check-w00: build
	./app/bin/csctl check module W00 --yes

check-w01: build
	./app/bin/csctl check module W01 --yes
