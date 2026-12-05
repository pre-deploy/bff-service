APP_PATH := ./cmd/app
REGISTRY ?= docker.io/learngolang

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

export VERSION COMMIT DATE

.PHONY: build-main version ko-push gen-api

build-main:
	go build cmd/app/main.go

version:
	@echo "Version: $(VERSION) | Commit: $(COMMIT) | Date: $(DATE)"

ko-push: 
	KO_DOCKER_REPO=$(REGISTRY) ko build --tags "$(VERSION),$(COMMIT),latest" $(APP_PATH)

# go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
gen-api:
	go generate ./internal/api/downstream/...
	go generate ./internal/api/upstream/...
