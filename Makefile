.PHONY: clean check test build release-test

TAG_NAME := $(shell git tag -l --contains HEAD)
SHA := $(shell git rev-parse --short HEAD)
VERSION := $(if $(TAG_NAME),$(TAG_NAME),$(SHA))
BUILD_DATE := $(shell date -u '+%Y-%m-%d_%I:%M:%S%p')

BIN_OUTPUT := $(if $(filter $(shell go env GOOS), windows), lobicornis.exe, lobicornis)

IMAGE_NAME := traefik/lobicornis

default: clean check test build

test: clean
	go test -v -cover ./...

lint:
	golangci-lint run

clean:
	rm -rf dist/ cover.out

build: clean
	@echo Version: $(VERSION) $(BUILD_DATE)
	CGO_ENABLED=0 go build -trimpath -ldflags '-s -w -X "main.version=${VERSION}" -X "main.commit=${SHA}" -X "main.date=${BUILD_DATE}"' -o ${BIN_OUTPUT} ./cmd/

release-test:
	goreleaser --skip=publish --snapshot --clean

image: export GOOS := linux
image: build
	docker build -f buildx.Dockerfile -t $(IMAGE_NAME) .
