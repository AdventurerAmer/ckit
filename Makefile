VERSION := -ldflags="-X 'main.version=$$(git describe --tags --always)'"

.PHONY: version
version:
	@git describe --tags --always

.PHONY: run-auth

run-auth:
	@go build $(VERSION) -o ./bin/auth ./cmd/auth 
	@APP_ENV=development PORT=3030 ./bin/auth