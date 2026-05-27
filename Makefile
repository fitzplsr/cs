.PHONY: setup build test verify init status serve check-changed start-w00 start-w01 check-w00 check-w01

setup:
	$(MAKE) -C app setup

build:
	$(MAKE) -C app build

test:
	$(MAKE) -C app test

verify:
	$(MAKE) -C app verify

init: build
	./app/bin/csctl init

status: build
	./app/bin/csctl status

serve: build
	./app/bin/csctl serve --port 8080

serve-host: build
	./app/bin/csctl serve --host 10.0.4.115 --port 8080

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
