# Release a change

This guide shows how to release a change to the dev environment and how to roll it back. For the deployment model, see [How the API works](../explanation/how-it-works.md#deployment).

## Release a change

1. Open a pull request to `main`.
2. Make sure that the `pr` workflow passes.
3. Merge the pull request.

Each push to `main` starts the `release` workflow. The workflow does these steps:

1. It builds the API image and the migrations image with `make image`.
2. It scans the two images with `make image/scan`.
3. It gets AWS credentials through OIDC.
4. It pushes the images to the `backend` and `migrations` repositories in Amazon ECR. The tag is the commit SHA.
5. It signs each image by digest with Cosign and an AWS KMS key.
6. It gets a token from a GitHub App for the `demo-gitops` repository.
7. It writes the two digests to `envs/dev/apps/backend/release.yaml` in `demo-gitops`.
8. It pushes a commit with the message `Release backend <short-sha>`.

The workflow runs one release at a time. If a release runs, a new release waits until it completes.

A merge that changes only documentation also starts a release.

## Check the release

1. In the **Actions** tab of this repository, make sure that the `release` run passes.
2. In `demo-gitops`, find the commit `Release backend <short-sha>`.
3. Make sure that the commit changes `image.digest` and `migrations.digest` in `envs/dev/apps/backend/release.yaml`.
4. In Argo CD, make sure that the backend application is `Synced` and `Healthy`.
5. Make sure that the migrations job completes successfully.
6. Make sure that all API pods are ready.

The readiness probe uses `/healthz`. Thus, a ready pod has a working database connection.

## Roll back a release

To roll back, revert the digest commit in the `demo-gitops` repository.

1. In `demo-gitops`, find the commit `Release backend <short-sha>` of the bad release.
2. Revert the commit:

   ```sh
   git revert <commit>
   ```

3. Push the revert to `main` of `demo-gitops`. If `main` is protected, open a pull request and merge it.
4. In Argo CD, make sure that the backend application is `Synced` and `Healthy`.
5. Make sure that the image digest in the pods is the digest of the previous release.

The next push to `main` in this repository releases new digests again. Thus, also revert or fix the bad change in this repository.

### Rollback and migrations

A rollback does not run the down migrations. The previous migrations image runs `migrate up` again.

If the bad release added a migration, the database version is newer than the files in the previous migrations image. In this condition, `migrate up` fails, and the rollback stops at the migrations job. If the bad release added a migration, do not roll back. Release a fix in this repository instead. For more information, see [Add a database migration](add-migration.md).
