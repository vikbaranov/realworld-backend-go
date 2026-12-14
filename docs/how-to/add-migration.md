# Add a database migration

This guide shows how to add a schema change with [golang-migrate](https://github.com/golang-migrate/migrate). It also shows how to update the [Jet](https://github.com/go-jet/jet) code in `.gen/`.

## Prerequisites

- Docker with the Compose plugin.
- GNU Make.
- The `migrate` CLI from golang-migrate.
- The `jet` CLI from Jet. Use the Jet version in `go.mod`.

The local database is the `postgres` service from `docker-compose.yaml`. The Makefile targets connect to it on `localhost:5432` as the `postgres` user and use the `realworld` database. The default local password is `postgres`.

## Rules for a migration

- Put each change in a new pair of files. Do not change a migration that is on `main`.
- Write a `.down.sql` file that reverses the `.up.sql` file.
- Make the change compatible with the API version that runs now. During a rollout, old pods and new pods use the same database.
- A rollback of a release does not run the down migrations. See [Release a change](release.md#rollback-and-migrations).

## 1. Create the migration files

1. Create the files:

   ```sh
   make db/migrations/new name=<short_name>
   ```

2. Make sure that the command created two files in `migrations/`: `<number>_<short_name>.up.sql` and `<number>_<short_name>.down.sql`.

The number is sequential with six digits, for example `000007`.

## 2. Write the SQL

1. Write the schema change in the `.up.sql` file.
2. Write the reverse change in the `.down.sql` file.

## 3. Apply the migration locally

1. Build the migrations image and apply all migrations:

   ```sh
   make up/db/build
   ```

2. Make sure that the command stops with exit code `0`.

This target starts PostgreSQL, builds the migrations image with the new files and runs it.

## 4. Update the Jet code

1. Generate the Jet code from the local database:

   ```sh
   make jet password=postgres
   ```

2. Make sure that the `.gen/realworld/public/` folder contains the changes for the new schema.
3. Update the services in `internal/services/` to use the new tables or columns.

## 5. Test the down migration

1. Apply all down migrations:

   ```sh
   make db/migrations/down password=postgres
   ```

2. Type `y` to confirm.
3. Apply all up migrations again:

   ```sh
   make db/migrations/up password=postgres
   ```

4. Type `y` to confirm.

The down target reverts all migrations, not only the last one.

## 6. Run the tests

1. Run the unit tests and the API tests. See [Run the tests](run-tests.md).

## Repair a dirty database

If a migration fails, golang-migrate marks the database as dirty. Then it does not apply more migrations.

1. Fix the SQL in the migration file.
2. Find the last version that applied successfully.
3. Set the version:

   ```sh
   make db/migrations/force password=postgres version=<version>
   ```

4. Type `y` to confirm.
5. Apply the migrations again with `make up/db/build`.

## Reset the local database

1. Delete the local database, apply all migrations and generate the Jet code again:

   ```sh
   make db/clear password=postgres
   ```

2. Type `y` to confirm.

This target deletes the compose volumes and the `.gen/` folder.
