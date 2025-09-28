# Makefile

APP_NAME = pi-status-api
GO = go

.PHONY: all build run clean

all: build

build:
	$(GO) build -o build/$(APP_NAME).exe main.go

run:
	$(GO) run main.go

clean:
	rm -f $(APP_NAME)
