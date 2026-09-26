#!/bin/sh
# Proves a dump actually restores: loads it into a throwaway postgres:16-alpine
# container (never the real DB) and checks the schema and seed data came back.
# Defaults to the newest dump in $BACKUP_DIR.
#
# Usage: deploy/verify-backup.sh [deploy/backups/travel_agency-<timestamp>.sql.gz]
set -eu

cd "$(dirname "$0")/.."

BACKUP_DIR="${BACKUP_DIR:-$(pwd)/deploy/backups}"
DUMP="${1:-$(ls -1t "$BACKUP_DIR"/travel_agency-*.sql.gz 2>/dev/null | head -n 1)}"
[ -n "$DUMP" ] && [ -f "$DUMP" ] || { echo "verify failed: no dump found" >&2; exit 1; }

gunzip -t "$DUMP"

NAME="backup-verify-$$"
trap 'docker rm -f "$NAME" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NAME" -e POSTGRES_USER=travel -e POSTGRES_PASSWORD=x \
  -e POSTGRES_DB=travel_agency postgres:16-alpine >/dev/null

# The image starts a temporary server for initdb, then restarts it; only the
# second "ready" line is the real one.
for _ in $(seq 1 60); do
  [ "$(docker logs "$NAME" 2>&1 | grep -c 'ready to accept connections')" -ge 2 ] && break
  sleep 1
done

gunzip -c "$DUMP" | docker exec -i "$NAME" psql -U travel -d travel_agency -v ON_ERROR_STOP=1 -q >/dev/null

q() { docker exec "$NAME" psql -U travel -d travel_agency -tAc "$1"; }
tables="$(q "select count(*) from information_schema.tables where table_schema='public'")"
tours="$(q "select count(*) from tours")"
clients="$(q "select count(*) from clients")"
echo "verified $DUMP: tables=$tables tours=$tours clients=$clients"
# Every prod DB has seeded tours; an empty one means a dump with no data.
[ "$tables" -gt 0 ] && [ "$tours" -gt 0 ] || { echo "verify failed: dump restored empty" >&2; exit 1; }
