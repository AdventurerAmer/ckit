.PHONY: build-sandbox run-sandbox

build-sandbox:
	@go build -o ./bin/sandbox ./cmd/sandbox 

run-sandbox: build-sandbox
	@APP_ENV=local ./bin/sandbox

.PHONY: test
test:
	@go test -count=1 ./...