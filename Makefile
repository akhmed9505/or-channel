BINARY=or-channel
BIN_DIR=bin

.PHONY: build test run clean help

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) main.go

test:
	go test -v ./...

run:
	go run main.go

clean:
	rm -rf $(BIN_DIR)

help: 
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'