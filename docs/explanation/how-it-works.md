# How the API works

This document explains how the API serves requests, reports its health, connects to the database and gets to the cluster.

## Process

The API is one Go binary, `cmd/api`. It reads its configuration from environment variables when it starts. If a `.env` file is in the working folder, the API loads it first. Variables that are already set in the environment have priority over the `.env` file.

If a required variable is missing or a value is not valid, the API stops with an error. The API also stops if the first connection to the database fails.

When the API gets `SIGINT` or `SIGTERM`, it stops to accept new connections. It then waits a maximum of 5 seconds for active requests to complete.

For each variable, see [Configuration](../reference/configuration.md).

## Routes

The API uses [httprouter](https://github.com/julienschmidt/httprouter). All routes are in `cmd/api/routes.go`.

| Path | Purpose |
|------|---------|
| `/api/...` | The RealWorld API: users, profiles, articles, comments, favorites and tags. |
| `/livez` | Liveness check. |
| `/healthz` | Readiness check. |
| `/metrics` | Prometheus metrics. |

The RealWorld API routes follow the [RealWorld API specification](https://github.com/realworld-apps/realworld). Authenticated routes need the `Authorization: Token <token>` header. The token is a JWT that the API signs with `JWT_KEY`.

All endpoints use the same port, `PORT`. The `/metrics` endpoint does not have authentication.

## Health endpoints

| Endpoint | What it checks | Success | Failure |
|----------|----------------|---------|---------|
| `/livez` | Only that the process serves HTTP. It does not use the database. | `200` with `{}` | No response |
| `/healthz` | That the database replies to a ping. | `200` with `{}` | `500` with an `errors` object |

The Helm chart uses `/healthz` for the readiness probe. It uses `/livez` for the liveness probe and the startup probe. Thus, a database failure removes the pod from the service, but Kubernetes does not restart the pod.

## Metrics

The `/metrics` endpoint serves metrics in the Prometheus text format. The registry contains these metrics:

- `http_request_duration_seconds`: a histogram of request durations. It uses the default Prometheus buckets.
- The Go runtime metrics (`go_*`).
- The process metrics (`process_*`).

The histogram gives the RED metrics: rate, errors and duration. It has these labels:

| Label | Value |
|-------|-------|
| `method` | The HTTP method. A method that is not standard becomes `OTHER`. |
| `route` | The route template, for example `/api/articles/:slug`. A request that matches no route gets `unmatched`. |
| `status` | The HTTP status code. |

The `route` label contains the template, not the real path. Thus, the number of label values stays small. The histogram includes `/livez` and `/healthz`. It does not include `/metrics`.

## Logs

The API writes logs to stdout in JSON, one object for each line. For each request, the API writes one access log line with these fields:

| Field | Value |
|-------|-------|
| `time` | The time of the log line. |
| `level` | `INFO`. |
| `msg` | `request`. |
| `method` | The HTTP method, as in the metrics. |
| `route` | The route template, as in the metrics. |
| `status` | The HTTP status code. |
| `duration_ms` | The request duration in milliseconds. |
| `bytes` | The size of the response body in bytes. |

The access log does not contain the raw path or the query string. Errors go to the same JSON log with the level `ERROR`.

Errors at startup are different. The API writes them as plain text to stderr and then stops.

## Database connection

The API connects to PostgreSQL with the `lib/pq` driver. The `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DB`, `POSTGRES_USER` and `POSTGRES_PASSWORD` variables set the connection.

### TLS

`POSTGRES_SSLMODE` sets the TLS mode. The default is `verify-full`. Thus, the API makes sure that the server certificate is valid and that the host name is correct. The API accepts only `disable`, `require`, `verify-ca` and `verify-full`.

With `verify-ca` or `verify-full`, the API uses the CA bundle in `POSTGRES_SSLROOTCERT`. The default is `/etc/ssl/certs/rds-global-bundle.pem`. The `Dockerfile` adds the Amazon RDS global CA bundle at this path. The build checks the SHA-256 checksum of the bundle.

The local compose stack sets `POSTGRES_SSLMODE=disable`, because the local PostgreSQL does not use TLS.

### Connection pool

| Limit | Variable | Default |
|-------|----------|---------|
| Maximum open connections | `DB_MAX_OPEN_CONNS` | `10` |
| Maximum idle connections | `DB_MAX_IDLE_CONNS` | `5` |
| Maximum connection lifetime | `DB_CONN_MAX_LIFETIME` | `30m` |

The API does not start if `DB_MAX_IDLE_CONNS` is more than `DB_MAX_OPEN_CONNS`. Set `DB_MAX_OPEN_CONNS` so that all replicas together stay below the connection limit of the database.

## Migrations image

The `Dockerfile.migrations` file builds a separate image from `migrate/migrate`. The image contains the SQL files from `migrations/` and the Amazon RDS global CA bundle.

When the container starts, it runs `migrate up` once and stops. It reads the same `POSTGRES_*` variables as the API. Its TLS defaults are:

| Variable | Default in the image |
|----------|----------------------|
| `POSTGRES_SSLMODE` | `verify-full` |
| `POSTGRES_SSLROOTCERT` | `/migrations/rds-global-bundle.pem` |

The image sets the other `POSTGRES_*` variables to placeholder values. You must set them when you run the container.

In the compose stack, the `api` service starts only after the `migrations` service completes successfully. In the cluster, the Helm chart runs the migrations image as an Argo CD `Sync` hook job in sync wave `-1`.

## Deployment

The deployment uses a GitOps model. This repository builds and publishes the images. Other repositories contain the cluster configuration.

1. A change merges to `main`.
2. The `release` workflow builds the API image and the migrations image for `linux/amd64`. Trivy scans both images.
3. The workflow pushes both images to Amazon ECR, in the `backend` and `migrations` repositories. The tag is the commit SHA.
4. The workflow gets the digest of each image.
5. Cosign signs each image by digest with an AWS KMS key. The signature goes to ECR next to the image. The workflow does not send it to the Rekor transparency log.
6. A GitHub App gives the workflow write access to the `demo-gitops` repository.
7. The workflow writes the two digests to `envs/dev/apps/backend/release.yaml` in `demo-gitops` and pushes a commit.
8. Argo CD finds the new commit and deploys the images by digest.

The cluster side is in these repositories:

| Repository | Contents |
|------------|----------|
| `vikbaranov/demo-gitops` | The Argo CD applications and the values for each environment. |
| `vikbaranov/demo-helm-charts` | The `app` Helm chart: the deployment, the migrations job, the probes and the metrics scrape. |

For the CI details, see [CI](../reference/ci.md). For the release procedure, see [Release a change](../how-to/release.md).
