.PHONY: build run clean test install deps dev lint format build-windows build-linux build-macos build-all

# Variables
APP_NAME=laravel-herd-installer
BUILD_DIR=build
MAIN_CMD=main.go

# Comandos
build:
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_CMD)

run:
	go run $(MAIN_CMD)

clean:
	rm -rf $(BUILD_DIR)

test:
	go test -v ./...

install: build
	cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/$(APP_NAME)

deps:
	go mod tidy
	go mod download

# Comandos para desarrollo
dev:
	go run $(MAIN_CMD)

lint:
	golangci-lint run

format:
	go fmt ./...

# Comandos para diferentes sistemas operativos
build-windows:
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME).exe $(MAIN_CMD)

build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux $(MAIN_CMD)

build-macos:
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-macos $(MAIN_CMD)

build-all: build-windows build-linux build-macos