# Run the API locally

In this tutorial, you start the API, the database and the migrations in Docker Compose. Then you send your first API requests.

## Prerequisites

- Git.
- Docker with the Compose plugin.
- GNU Make.
- curl.

Ports `8080` and `5432` on `127.0.0.1` must be free.

## 1. Get the code

1. Clone the repository with its submodule:

   ```sh
   git clone --recurse-submodules https://github.com/vikbaranov/realworld-backend-go.git
   ```

2. Go to the repository folder:

   ```sh
   cd realworld-backend-go
   ```

The `realworld` submodule contains the RealWorld API specification and the Hurl API tests. The stack does not need the submodule, but the API tests need it.

## 2. Start the stack

1. Build the images and start the stack:

   ```sh
   make up/build
   ```

2. Wait for the command to complete. The command waits until all services are ready.

The stack has three services:

| Service | What it does |
|---------|--------------|
| `postgres` | Runs PostgreSQL. The data stays in the `postgres-data` Docker volume. |
| `migrations` | Applies all migrations from `migrations/` and then stops. |
| `api` | Runs the API on `http://localhost:8080`. It starts after the migrations complete successfully. |

The `docker-compose.yaml` file sets local values for the database credentials and the JWT key. These values are for local use only.

## 3. Check the health of the API

1. Send a request to the readiness endpoint:

   ```sh
   curl -i http://localhost:8080/healthz
   ```

2. Make sure that the status is `200 OK` and the body is `{}`.

## 4. Send your first API requests

1. Register a user:

   ```sh
   curl -s -X POST http://localhost:8080/api/users \
     -H 'Content-Type: application/json' \
     -d '{"user":{"username":"demo","email":"demo@example.com","password":"demo-password"}}'
   ```

2. Make sure that the response contains a `user` object with a `token` field.

3. Get the list of tags:

   ```sh
   curl -s http://localhost:8080/api/tags
   ```

4. Make sure that the response is `{"tags":[]}`.

For an authenticated request, send the token in the `Authorization: Token <token>` header.

## 5. See the logs and the metrics

1. Show the access log of the API:

   ```sh
   docker compose logs api
   ```

2. Make sure that each request has one JSON line with `"msg":"request"`.

3. Show the request metrics:

   ```sh
   curl -s http://localhost:8080/metrics | grep http_request_duration_seconds_count
   ```

## 6. Stop the stack

1. Stop the stack:

   ```sh
   make down
   ```

The `make down` command keeps the `postgres-data` volume. To delete the data too, run `docker compose down -v`.

## Next steps

- [Run the tests](../how-to/run-tests.md).
- [Learn how the API works](../explanation/how-it-works.md).
