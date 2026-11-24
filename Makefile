SHELL := /bin/sh

SERVICES := gateway auth-service content-service moderation-service marketplace-service
BIN_DIR := bin

.PHONY: help tidy build test vet fmt docker-build docker-up docker-down docker-logs clean

help:
	@echo "make tidy          - porządkuje zależności Go"
	@echo "make build         - buduje wszystkie usługi do $(BIN_DIR)/"
	@echo "make test          - uruchamia testy"
	@echo "make vet           - uruchamia go vet"
	@echo "make fmt           - formatuje kod"
	@echo "make docker-build  - buduje obrazy Dockera"
	@echo "make docker-up     - uruchamia stos w Dockerze"
	@echo "make docker-down   - zatrzymuje stos"
	@echo "make docker-logs   - podgląd logów"

tidy:
	go mod tidy

build:
	@mkdir -p $(BIN_DIR)
	@for service in $(SERVICES); do \
		echo "build $$service"; \
		CGO_ENABLED=0 go build -trimpath -o $(BIN_DIR)/$$service ./cmd/$$service || exit 1; \
	done

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

docker-build:
	docker compose build

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

clean:
	rm -rf $(BIN_DIR)
