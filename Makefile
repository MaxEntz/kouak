VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.Version=$(VERSION) -X github.com/MaxEntz/kouak/internal/server.BuildVersion=$(VERSION)
DEV_DIR := .dev
DEV_ADDR := 127.0.0.1:7677

.PHONY: build test vet fmt check run-server run-client sim dist deb deploy clean

build: ## Compile kouak et kouak-server dans bin/
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

test: ## Lance tous les tests
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

check: vet test ## vet + tests (à lancer avant chaque commit)
	@test -z "$$(gofmt -l .)" || (echo "fichiers non formatés :"; gofmt -l .; exit 1)

run-server: build ## Serveur local de dev sur 127.0.0.1:7677, base dans .dev/
	@mkdir -p $(DEV_DIR)
	./bin/kouak-server -addr $(DEV_ADDR) -db $(DEV_DIR)/kouak.db -motd "serveur de dev"

run-client: build ## Client branché sur le serveur local, config isolée dans .dev/
	@mkdir -p $(DEV_DIR)/config $(DEV_DIR)/cache
	XDG_CONFIG_HOME=$(PWD)/$(DEV_DIR)/config XDG_CACHE_HOME=$(PWD)/$(DEV_DIR)/cache KOUAK_SERVER=$(DEV_ADDR) ./bin/kouak

sim: ## Simulation d'équilibrage (taux de drop, économie)
	go run ./tools/sim

dist: ## Binaires pour macOS/Linux (amd64, arm64) dans dist/
	@rm -rf dist && mkdir -p dist
	@for os in darwin linux; do for arch in amd64 arm64; do \
		echo "-> $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o dist/kouak-$$os-$$arch ./cmd/kouak; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o dist/kouak-server-$$os-$$arch ./cmd/kouak-server; \
	done; done

deb: dist ## Paquets .deb (client + serveur) dans dist/, construits dans Docker si dpkg-deb manque
	@if command -v dpkg-deb >/dev/null; then scripts/build-deb.sh $(VERSION); \
	else docker run --rm -v "$(PWD)":/src -w /src ubuntu:24.04 scripts/build-deb.sh $(VERSION); fi

deploy: ## Déploie kouak-server sur le LXC (KOUAK_HOST=root@ip pour changer)
	./deploy/deploy.sh

clean:
	rm -rf bin dist $(DEV_DIR)

help:
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[33m%-12s\033[0m %s\n", $$1, $$2}'
