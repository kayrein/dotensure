BINARY_NAME=dotensure
PACKAGE_PATH=github.com/kayrein/dotensure

VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -X internal.version=$(VERSION)

.PHONY: build install clean

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME) cmd/dotensure/*

install:
	go install -ldflags "$(LDFLAGS)" $(PACKAGE_PATH)

clean:
	rm -f $(BINARY_NAME)
