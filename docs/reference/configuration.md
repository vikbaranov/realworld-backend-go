# Configuration

The API reads its configuration from environment variables at startup. If a `.env` file is in the working folder, the API loads it first. A variable in the environment has priority over the same variable in `.env`. The `.env.template` file has an example for local use.

If a required variable is missing or a value is not valid, the API does not start.

## API

| Variable | Required | Default | Purpose |
|----------|----------|---------|---------|
| `PORT` | Yes | None | The TCP port for all endpoints. Must be an integer. |
| `JWT_ISS` | Yes | None | The `iss` claim in the JWTs that the API issues. |
| `JWT_KEY` | Yes | None | The key that signs and verifies the JWTs. Keep it secret. |
| `JWT_VALID_FOR_SECONDS` | Yes | None | The validity period of a JWT, in seconds. Must be an integer. |

## Database connection

| Variable | Required | Default | Purpose |
|----------|----------|---------|---------|
| `POSTGRES_HOST` | Yes | None | The host name of the PostgreSQL server. |
| `POSTGRES_PORT` | Yes | None | The port of the PostgreSQL server. Must be an integer. |
| `POSTGRES_DB` | Yes | None | The database name. |
| `POSTGRES_USER` | Yes | None | The database user. |
| `POSTGRES_PASSWORD` | Yes | None | The password of the database user. Keep it secret. |
| `POSTGRES_SSLMODE` | No | `verify-full` | The TLS mode. Allowed values: `disable`, `require`, `verify-ca`, `verify-full`. |
| `POSTGRES_SSLROOTCERT` | No | `/etc/ssl/certs/rds-global-bundle.pem` | The CA bundle that verifies the server certificate. The API uses it only with `verify-ca` and `verify-full`. |

## Database connection pool

| Variable | Required | Default | Purpose |
|----------|----------|---------|---------|
| `DB_MAX_OPEN_CONNS` | No | `10` | The maximum number of open connections. Must be a non-negative integer. `0` means no limit. |
| `DB_MAX_IDLE_CONNS` | No | `5` | The maximum number of idle connections. Must be a non-negative integer. Must not be more than `DB_MAX_OPEN_CONNS`. |
| `DB_CONN_MAX_LIFETIME` | No | `30m` | The maximum lifetime of a connection. Uses the Go duration format, for example `30m` or `1h`. `0` means no limit. |

## Migrations image

The migrations image reads these variables. It does not read the other variables.

| Variable | Default in the image | Purpose |
|----------|----------------------|---------|
| `POSTGRES_HOST` | Placeholder | The host name of the PostgreSQL server. You must set it. |
| `POSTGRES_PORT` | Placeholder | The port of the PostgreSQL server. You must set it. |
| `POSTGRES_DB` | Placeholder | The database name. You must set it. |
| `POSTGRES_USER` | Placeholder | The database user. You must set it. |
| `POSTGRES_PASSWORD` | Placeholder | The password of the database user. You must set it. |
| `POSTGRES_SSLMODE` | `verify-full` | The TLS mode. |
| `POSTGRES_SSLROOTCERT` | `/migrations/rds-global-bundle.pem` | The CA bundle that verifies the server certificate. |

## Values in the local compose stack

The `docker-compose.yaml` file sets these values for the `api` service. A variable in the shell or in `.env` replaces the value in the second column.

| Variable | Value |
|----------|-------|
| `PORT` | `8080` in the container. The host port is `${PORT:-8080}`. |
| `JWT_ISS` | `${JWT_ISS:-http://localhost}` |
| `JWT_KEY` | `${JWT_KEY:-local-dev-only-jwt-key}` |
| `JWT_VALID_FOR_SECONDS` | `${JWT_VALID_FOR_SECONDS:-3600}` |
| `POSTGRES_HOST` | `postgres` |
| `POSTGRES_PORT` | `5432` in the container. The host port is `${POSTGRES_PORT:-5432}`. |
| `POSTGRES_DB` | `${POSTGRES_DB:-realworld}` |
| `POSTGRES_USER` | `${POSTGRES_USER:-postgres}` |
| `POSTGRES_PASSWORD` | `${POSTGRES_PASSWORD:-postgres}` |
| `POSTGRES_SSLMODE` | `disable` |
| `DB_MAX_OPEN_CONNS` | `${DB_MAX_OPEN_CONNS:-10}` |
| `DB_MAX_IDLE_CONNS` | `${DB_MAX_IDLE_CONNS:-5}` |
| `DB_CONN_MAX_LIFETIME` | `${DB_CONN_MAX_LIFETIME:-30m}` |

The `migrations` service gets the same `POSTGRES_*` values. These values are for local use only.
