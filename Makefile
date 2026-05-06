.PHONY: build watch run clean tidy

BINARY   := puddle
BUILD_DIR := ./build

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/$(BINARY)

watch:
	air

run: build watch

clean:
	rm -rf $(BUILD_DIR)

tidy: 
	go mod tidy
