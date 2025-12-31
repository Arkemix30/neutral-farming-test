# Database Migrations

This folder contains SQL migration files for the irrigation management system.

## Structure
Migration files are named with a numerical prefix and description.

- `*.up.sql`: Applies changes to the database.
- `*.down.sql`: Reverts changes.

## Usage
Use a migration tool like `migrate` to apply migrations in order.

Example:
```
migrate -path ./migrations -database "postgres://user:password@localhost/dbname?sslmode=disable" up
```

## Database
- PostgreSQL
- Schema based on GORM models in `internal/model/models.go`