# getting a version from git.
VERSION := -ldflags="-X 'main.version=$$(git describe --tags --always)'"

.PHONY: version
version:
	@git describe --tags --always

# secrets
.PHONY: auth-keys
auth-keys:
	@mkdir -p secrets/auth
	@test ! -e secrets/auth/ed25519.pem || (echo "secrets/auth/ed25519.pem exists, keeping it" && exit 1)
	@umask 077 && openssl genpkey -algorithm ed25519 -out secrets/auth/ed25519.pem
	@openssl pkey -in secrets/auth/ed25519.pem -pubout -out secrets/auth/ed25519.pub.pem
	@ls -l secrets

# infrastructure 
POSTGRES_AUTH_DSN := postgres://ckit:ckit@localhost:5432/auth?sslmode=disable
POSTGRES_MIGRATIONS := ./auth/migrations/postgres

.PHONY:  create-auth-mig

auth-migrate-new:
	@migrate create -ext sql -dir $(POSTGRES_MIGRATIONS) -seq $(NAME)

MIGRATE := migrate -database $(POSTGRES_AUTH_DSN) -path=$(POSTGRES_MIGRATIONS)

auth-migrate-up:
	@$(MIGRATE) up

auth-migrate-down:
	@$(MIGRATE) down 1

auth-migrate-version:
	@$(MIGRATE) version

# services
.PHONY: run-auth

run-auth:
	@go build $(VERSION) -o ./bin/auth ./cmd/auth 
	@APP_ENV=development PORT=3030 POSTGRES_DSN=$(POSTGRES_AUTH_DSN) ./bin/auth