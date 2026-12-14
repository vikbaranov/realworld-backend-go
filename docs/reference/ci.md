# CI

The CI uses GitHub Actions. The workflows are in `.github/workflows/`. All actions are pinned to a commit SHA.

## Workflows

| Workflow | File | Trigger | Jobs |
|----------|------|---------|------|
| `pr` | `pr.yml` | Each pull request | `check` |
| `release` | `release.yml` | Each push to `main` | `release` |

## `pr` workflow

The `check` job runs on `ubuntu-24.04` with the `contents: read` permission.

| Step | Command or action |
|------|-------------------|
| Check out the code and the submodules | `actions/checkout` with `submodules: true` |
| Install Go | `actions/setup-go` with the version from `go.mod` |
| Lint | `make lint` |
| Unit tests | `go test ./...` |
| API tests | `make test-api` |
| Build and scan the images | `make image image/scan` |

The `pr` workflow does not use secrets or variables.

## `release` workflow

The `release` job runs on `ubuntu-24.04`. It has the `contents: read` and `id-token: write` permissions. The concurrency group `release` lets only one release run at a time. A new release does not cancel a release that runs.

### Workflow environment

| Name | Value | Purpose |
|------|-------|---------|
| `AWS_REGION` | `us-east-1` | The AWS Region of Amazon ECR and the KMS key. |
| `GITOPS_REPO` | `demo-gitops` | The GitOps repository that gets the digests. |
| `RELEASE_FILE` | `envs/dev/apps/backend/release.yaml` | The file in the GitOps repository that contains the digests. |
| `YQ_IMAGE` | `mikefarah/yq` image, pinned by digest | The tool that writes the digests to `RELEASE_FILE`. |

### Steps

| Step | What it does |
|------|--------------|
| Check out the code | Checks out this repository. |
| Build and scan | Runs `make image image/scan`. |
| AWS credentials | Assumes the IAM role in `ECR_PUSH_ROLE_ARN` through OIDC. |
| ECR login | Authenticates Docker to the Amazon ECR registry of the account. |
| Push | Pushes `realworld-backend:local` to the `backend` repository and `realworld-migrations:local` to the `migrations` repository. The tag is the commit SHA. The step records the digest of each image. |
| Install Cosign | Installs Cosign `v2.6.6`. |
| Sign | Signs the two images by digest with the KMS key in `COSIGN_KMS_KEY_ARN`. The step uses `--tlog-upload=false`, so it does not send the signature to Rekor. |
| GitHub App token | Gets a token with the `contents: write` permission for the GitOps repository. |
| Check out the GitOps repository | Checks out `demo-gitops` into `gitops/` with the token. |
| Commit digests to GitOps | Writes `.image.digest` and `.migrations.digest` in `RELEASE_FILE`. Commits the change as the GitHub App bot with the message `Release backend <short-sha>`. Pushes the commit. |

### Secrets and variables

| Name | Type | Purpose |
|------|------|---------|
| `ECR_PUSH_ROLE_ARN` | Variable | The ARN of the IAM role that pushes images to Amazon ECR and signs with the KMS key. |
| `COSIGN_KMS_KEY_ARN` | Variable | The ARN of the AWS KMS key that Cosign uses to sign the images. |
| `GITOPS_WRITER_CLIENT_ID` | Variable | The client ID of the GitHub App that writes to the GitOps repository. |
| `GITOPS_WRITER_PRIVATE_KEY` | Secret | The private key of the same GitHub App. |

The GitHub App must be installed on the `demo-gitops` repository with write access to the contents.
