#!/bin/sh
# Applies the GoAdmin system-table migration, then starts the admin server.
set -e

echo "admin: waiting for postgres at ${PGHOST}:${PGPORT} ..."
until pg_isready -h "${PGHOST}" -p "${PGPORT}" -U "${PGUSER}" >/dev/null 2>&1; do
  sleep 1
done

echo "admin: applying GoAdmin system tables ..."
PGPASSWORD="${PGPASSWORD}" psql \
  -h "${PGHOST}" -p "${PGPORT}" -U "${PGUSER}" -d "${PGDATABASE}" \
  -v ON_ERROR_STOP=1 -f /app/migrations/0001_goadmin_postgres.sql

echo "admin: starting server"
exec /app/admin
