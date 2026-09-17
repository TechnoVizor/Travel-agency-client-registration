#!/bin/sh
# Restore a dump produced by deploy/backup-db.sh. Destructive - drops and
# recreates every table in travel_agency first. Confirm the target dump
# before running (`ls -lt deploy/backups`).
#
# Usage: deploy/restore-db.sh deploy/backups/travel_agency-<timestamp>.sql.gz
set -eu

cd "$(dirname "$0")/.."

DUMP="${1:?usage: restore-db.sh <path-to-dump.sql.gz>}"

echo "This will DROP and recreate every table in travel_agency from $DUMP."
printf 'Type "yes" to continue: '
read -r confirm
[ "$confirm" = "yes" ] || { echo "aborted"; exit 1; }

# Stop api/admin first so nothing writes mid-restore.
docker compose -f docker-compose.yml -f docker-compose.prod.yml stop api admin

docker exec travel-agency-db-1 psql -U travel -d travel_agency \
  -v ON_ERROR_STOP=1 \
  -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
gunzip -c "$DUMP" | docker exec -i travel-agency-db-1 psql -U travel -d travel_agency -v ON_ERROR_STOP=1

docker compose -f docker-compose.yml -f docker-compose.prod.yml start api admin

echo "restore complete from $DUMP"
