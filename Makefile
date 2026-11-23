.PHONY: build run

build:
	@go build -o ./bin ./cmd/sandbox 

run: build
	@./bin/sandbox