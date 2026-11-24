.PHONY: build-sandbox run-sandbox

build-sandbox:
	@go build -o ./bin/sandbox ./cmd/sandbox 

run-sandbox: build-sandbox
	@APP_ENV=local PORT=8080 ./bin/sandbox