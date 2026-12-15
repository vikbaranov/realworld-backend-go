.PHONY: build
build:
	CGO_ENABLED=0 go build -ldflags '-s -w' -o ./bin/api ./cmd/api

.PHONY: confirm
confirm:
	@echo 'Are you sure? [y/N]' && read ans && [ $${ans:-N} = y ]

## db/clear password=$1: clear and rebuild database and run Jet generator
.PHONY: db/clear
db/clear: confirm
	docker compose down -v && rm -rf .gen && make up/db/build && make jet password=${password}

## db/migrations/down password=$1: apply all down database migrations
.PHONY: db/migrations/down
db/migrations/down: confirm
	migrate -path="./migrations" -database "postgres://postgres:${password}@localhost/realworld?sslmode=disable" down

## db/migrations/new name=$1: create a new database migration
.PHONY: db/migrations/new
db/migrations/new:
	migrate create -seq -ext=.sql -dir=./migrations ${name}

## db/migrations/up password=$1: apply all up database migrations
.PHONY: db/migrations/up
db/migrations/up: confirm
	migrate -path="./migrations" -database "postgres://postgres:${password}@localhost/realworld?sslmode=disable" up

## db/migrations/force password=$1 version=$2: force migration version
.PHONY: db/migrations/force
db/migrations/force: confirm
	migrate -path="./migrations" -database "postgres://postgres:${password}@localhost/realworld?sslmode=disable" force "${version}"

.PHONY: down
down:
	docker compose down

.PHONY: format
format:
	go fmt ./... && npx prettier --write .

## jet password=$1: run Jet generator 
.PHONY: jet
jet:
	jet -dsn="postgres://postgres:${password}@localhost/realworld?sslmode=disable" -schema=public -path=./.gen

.PHONY: run
run: up/db
	air

.PHONY: up
up:
	docker compose up --wait

.PHONY: up/build
up/build:
	docker compose up --wait --build

.PHONY: up/db
up/db:
	docker compose up migrations --exit-code-from migrations

.PHONY: up/db/build
up/db/build:
	docker compose up migrations --build --exit-code-from migrations

GOLANGCI_LINT_IMAGE := golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93

## lint: run golangci-lint
.PHONY: lint
lint:
	docker run --rm -v "$(CURDIR):/app" -w /app $(GOLANGCI_LINT_IMAGE) golangci-lint run ./...

TRIVY_IMAGE := aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36

## image: build the API and migrations images for linux/amd64
.PHONY: image
image:
	docker build --platform linux/amd64 -f Dockerfile -t realworld-backend:local .
	docker build --platform linux/amd64 -f Dockerfile.migrations -t realworld-migrations:local .

## image/scan: scan the local images for CRITICAL vulnerabilities
.PHONY: image/scan
image/scan:
	for img in realworld-backend:local realworld-migrations:local; do \
		docker run --rm -v /var/run/docker.sock:/var/run/docker.sock $(TRIVY_IMAGE) image --platform linux/amd64 --severity CRITICAL --exit-code 1 $$img || exit 1; \
	done

TEST_COMPOSE := docker compose -p realworld-api-tests --profile test
TEST_ENV := PORT=18080 POSTGRES_PORT=15432

## test-api: run the RealWorld Hurl API tests against a fresh docker compose stack
.PHONY: test-api
test-api:
	@test -f realworld/specs/api/hurl/auth.hurl || git submodule update --init realworld
	@$(TEST_ENV) $(TEST_COMPOSE) up -d --build --wait api || { $(TEST_COMPOSE) logs; $(TEST_COMPOSE) down -v; exit 1; }; \
	$(TEST_ENV) HURL_UID=$$(date +%s) $(TEST_COMPOSE) run --rm api-tests; status=$$?; \
	[ $$status -eq 0 ] || $(TEST_COMPOSE) logs api; \
	$(TEST_COMPOSE) down -v --remove-orphans; exit $$status

export BASE_REF ?= origin/main

## test-migration-compat: run the application and the API tests of BASE_REF on the schema of this checkout
.PHONY: test-migration-compat
test-migration-compat:
	@git merge-base --is-ancestor "$$BASE_REF" HEAD || \
		{ echo "$$BASE_REF is not an ancestor of HEAD. Rebase on the base branch, then run the check again."; exit 1; }
	@base=$$(mktemp -d) && git worktree add --quiet --detach "$$base" "$$BASE_REF" || exit 1; \
	image=realworld-migration-compat:$$(basename "$$base" | tr '[:upper:]' '[:lower:]'); \
	COMPOSE_FILE="docker-compose.yaml:$(CURDIR)/docker-compose.migration-compat.yaml" \
		MIGRATIONS_CONTEXT="$(CURDIR)" MIGRATIONS_IMAGE="$$image" \
		$(MAKE) -C "$$base" test-api; status=$$?; \
	git worktree remove --force "$$base"; \
	docker image rm "$$image" >/dev/null 2>&1 || \
		{ echo "The base branch did not build the migrations of this checkout. The result is not valid."; exit 1; }; \
	exit $$status
