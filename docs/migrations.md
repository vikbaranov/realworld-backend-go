# Database migrations

## Rule

Migrations follow the expand/contract pattern.

- Each migration must work with the application version that is released before it.
- Remove or rename a column or a table in a later release than the code that stops using it.

## Why

A release applies the migrations before the new pods start.
The old pods continue to run during the migration, and they use the new schema.
An image rollback does not roll back the schema.
Thus the previous application version must always work on the new schema.

## How to change the schema

Additive changes are safe in one release: a new table, a new nullable column, a new column with a default value, a new index.

Do a removal in two releases:

1. Release the code that does not use the column or the table.
1. Release the migration that removes it.

Do a rename in three releases:

1. Expand: add the new column. Release code that writes to the two columns and reads the old column. Copy the old data in a migration.
1. Release code that uses only the new column.
1. Contract: release the migration that removes the old column.

Apply the same steps when you add a `NOT NULL` constraint without a default value or change a column type.

## The check

The `migration-compat` job runs `make test-migration-compat` on each pull request.
The target does these steps:

1. It checks out the base branch (`BASE_REF`, default `origin/main`) in a temporary git worktree.
1. It applies the migrations of your checkout to a new database.
1. It builds the application from the base branch and runs it on that schema.
1. It runs the API tests of the base branch against that application.

The check fails if the application of the base branch does not work on the new schema.

To run the check locally, you need Docker:

```sh
git fetch origin
make test-migration-compat
```

The target stops if `BASE_REF` is not an ancestor of your checkout. Rebase on the base branch first.

## Limits of the check

- The database is empty. The check does not find a migration that fails on existing data.
- The check finds only the problems that the API tests cover.
- The check does not measure lock time. Keep long data changes out of schema migrations.
