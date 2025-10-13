# Database Package

This directory contains sqlc-generated database access code.

After defining your schema in `sql/schema.sql` and queries in `sql/query.sql`, run:

```bash
sqlc generate
```

This will generate type-safe Go code for database operations using pgx/v5.

## Configuration

See `sqlc.yaml` in the project root for sqlc configuration.
