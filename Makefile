COMPOSE ?= docker compose

.PHONY: build run run-local stop-volumes stop tools fmt fmt-check vet lint test tidy compose-check

build:
	$(COMPOSE) up -d --build

run:
	$(COMPOSE) up -d

run-local:
	$(MAKE) -C backend run

stop-volumes:
	$(COMPOSE) --profile app down --volumes

stop:
	$(COMPOSE) --profile app down

tools fmt fmt-check vet lint test tidy:
	$(MAKE) -C backend $@

compose-check:
	$(COMPOSE) --profile app config --quiet
