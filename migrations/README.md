# Database Migrations

This directory contains database migration files.

## Creating a new migration

```bash
./bin/migrate create <migration_name> sql
```

This will create a new migration file with an auto-incrementing number prefix.

## Running migrations

```bash
./bin/migrate up
```

## Checking migration status

```bash
./bin/migrate status
```

## More commands

See the migrate tool documentation for more options like `down`, `force`, etc.
