VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
GO_VERSION := $(shell go version | awk '{print $$3}')
MODULE     := github.com/cubbit/coco

LDFLAGS := -ldflags "-X $(MODULE)/cmd.Version=$(VERSION) \
                     -X $(MODULE)/cmd.Commit=$(COMMIT) \
                     -X $(MODULE)/cmd.GoVersion=$(GO_VERSION)"

LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' | \
		sort

.PHONY: build
build: fmt vet | $(LOCALBIN) ## Format, vet, and compile the binary to bin/coco
	go build $(LDFLAGS) -o $(LOCALBIN)/coco .

.PHONY: fmt
fmt: ## Run go fmt
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: clean
clean: ## Remove build artifacts (bin/)
	rm -rf $(LOCALBIN)

.PHONY: build-mac
build-mac: fmt vet | $(LOCALBIN) ## Cross-compile binaries for macOS (amd64 + arm64) to bin/
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(LOCALBIN)/coco-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(LOCALBIN)/coco-darwin-arm64 .

.PHONY: docker-build
docker-build: ## Build the Docker image (gigiozzz/coco-claude:latest)
	docker build -t gigiozzz/coco-claude:latest .

.PHONY: docker-build-mac
docker-build-mac: ## Build multi-arch Docker image for linux/amd64 + linux/arm64 (Apple Silicon)
	docker buildx build --platform linux/amd64,linux/arm64 -t gigiozzz/coco-claude:latest --load .

.PHONY: docker-push
docker-push: ## Push the Docker image to Docker Hub
	docker push gigiozzz/coco-claude:latest
