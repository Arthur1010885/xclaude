# xClaude — build e empacotamento
VERSION ?= 0.1.0
LDFLAGS := -s -w -X main.version=$(VERSION)
GOFLAGS := -trimpath
BIN := xclaude

.PHONY: help build test lint vet run install release clean

help: ## mostra esta ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## compila para a plataforma atual em ./bin/xclaude
	@mkdir -p bin
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o bin/$(BIN) ./cmd/xclaude
	@echo "bin/$(BIN) pronto"

test: ## roda os testes
	go test ./... -count=1

lint: vet ## alias de vet

vet: ## roda go vet
	go vet ./...

fmt: ## formata o código
	gofmt -w .

run: build ## compila e abre o xClaude
	./bin/$(BIN)

install: build ## instala em /usr/local/bin
	install -m 0755 bin/$(BIN) /usr/local/bin/$(BIN)
	@echo "instalado em /usr/local/bin/$(BIN)"

release: ## gera binários para todas as plataformas em ./dist
	@mkdir -p dist
	GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-linux-amd64 ./cmd/xclaude
	GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-linux-arm64 ./cmd/xclaude
	GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-darwin-amd64 ./cmd/xclaude
	GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-darwin-arm64 ./cmd/xclaude
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-windows-amd64.exe ./cmd/xclaude
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o dist/$(BIN)-windows-arm64.exe ./cmd/xclaude
	@ls -lh dist

clean: ## limpa artefatos
	rm -rf bin dist
