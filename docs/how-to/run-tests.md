# Run the tests

This guide shows how to run the same checks as the `pr` workflow. Run the commands from the root of the repository.

## Prerequisites

- Go. Use the version in `go.mod`.
- Docker with the Compose plugin.
- GNU Make.

The linter, the API tests and the image scan run in containers. You do not need to install golangci-lint, Hurl or Trivy.

## Run the unit tests

1. Run the unit tests:

   ```sh
   go test ./...
   ```

The unit tests do not need a database.

## Run the API tests

The API tests are the RealWorld Hurl tests in `realworld/specs/api/hurl`. The `realworld` submodule contains them.

1. Run the API tests:

   ```sh
   make test-api
   ```

2. Make sure that the command stops with exit code `0`.

The `make test-api` target does these steps:

1. If the submodule is not there, it runs `git submodule update --init realworld`.
2. It builds and starts a separate compose project, `realworld-api-tests`. The API uses port `18080` and PostgreSQL uses port `15432`. Thus, the tests do not interfere with a local stack on the default ports.
3. It runs the `api-tests` service. This service waits until `/healthz` returns `200`. Then it runs all `*.hurl` files against the API.
4. If a test fails, it shows the API logs.
5. It deletes the compose project and its volume.

Each run uses a new value for `HURL_UID`. Thus, the test data from one run does not conflict with the data from a different run.

## Run the linter

1. Run golangci-lint:

   ```sh
   make lint
   ```

The linter uses the configuration in `.golangci.yml`.

## Build and scan the images

1. Build the API image and the migrations image:

   ```sh
   make image
   ```

2. Scan the images:

   ```sh
   make image/scan
   ```

3. Make sure that the scan stops with exit code `0`.

`make image` builds `realworld-backend:local` and `realworld-migrations:local` for `linux/amd64`. `make image/scan` runs Trivy on the two images. The scan fails if Trivy finds a vulnerability with the `CRITICAL` severity.

## Run all checks as CI does

1. Run all checks in the same order as the `pr` workflow:

   ```sh
   make lint && go test ./... && make test-api && make image image/scan
   ```
