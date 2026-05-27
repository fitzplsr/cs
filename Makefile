.PHONY: setup build test verify check-systemd-service init status serve serve-host install-service uninstall-service check-changed start-w00 start-w01 check-w00 check-w01

HOST ?= 0.0.0.0
PORT ?= 8080
SERVICE_USER ?= $(shell id -un)

setup:
	$(MAKE) -C app setup

build:
	$(MAKE) -C app build

test:
	$(MAKE) -C app test

verify:
	$(MAKE) -C app verify
	bash scripts/checks/systemd/install-systemd-service.sh

check-systemd-service:
	bash scripts/checks/systemd/install-systemd-service.sh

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
