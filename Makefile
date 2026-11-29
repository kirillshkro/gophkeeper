# Convenience targets for running the PostgreSQL integration tests of the
# SQL storage adapter (internal/storage/sql).
#
# The database password lives in the Docker secret file secrets/db_password
# (see docker-compose.yml). It is exported as SQL_PASSWORD so the tests can
# build their DSN without the credential appearing in the source tree.

SQL_PASSWORD ?= $(shell cat secrets/db_password)

.PHONY: test-sql test-sql-db up down

# Start the PostgreSQL stack defined in docker-compose.yml.
up:
	docker compose up -d postgres

# Stop the PostgreSQL stack.
down:
	docker compose down

# Run the SQL storage integration tests against the compose PostgreSQL.
test-sql: up
	SQL_PASSWORD="$(SQL_PASSWORD)" go test ./internal/storage/sql/... -v -race

# Run the SQL storage integration tests against an already-started PostgreSQL.
test-sql-db:
	SQL_PASSWORD="$(SQL_PASSWORD)" go test ./internal/storage/sql/... -v -race
