#!/bin/sh
# Cron/systemd-timer target on the VPS (see docs/backups.md for install
# instructions). Dumps the prod Postgres, keeps the last $KEEP dumps, deletes
# older ones. Local-disk retention only, no off-site copy - see
# docs/backups.md for why that's a documented, deliberate scope limit.
set -eu

cd "$(dirname "$0")/.."

BACKUP_DIR="${BACKUP_DIR:-$(pwd)/deploy/backups}"
KEEP="${KEEP:-14}"
DB_CONTAINER="${DB_CONTAINER:-travel-agency-db-1}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT="$BACKUP_DIR/travel_agency-$STAMP.sql.gz"
TMP="$OUT.tmp"

mkdir -p "$BACKUP_DIR"
trap 'rm -f "$TMP"' EXIT

# pg_dump runs inside the existing db container so it always matches the
# server's own Postgres version - no separate pg_dump binary/version to keep
# in sync on the host.
# Dump to a file first, gzip second: POSIX sh has no pipefail, so with
# `pg_dump | gzip` a failed dump still leaves a valid empty .gz, and the
# rotation below would then delete real dumps to make room for it.
docker exec "$DB_CONTAINER" pg_dump -U travel -d travel_agency --no-owner > "$TMP"
# pg_dump ends every complete dump with this marker; a cut-off one lacks it.
tail -n 5 "$TMP" | grep -q 'PostgreSQL database dump complete' \
  || { echo "backup failed: dump is incomplete" >&2; exit 1; }
gzip -c "$TMP" > "$OUT"

# Delete all but the $KEEP newest dumps (only reached after a good dump).
ls -1t "$BACKUP_DIR"/travel_agency-*.sql.gz 2>/dev/null | tail -n "+$((KEEP + 1))" | while read -r old; do
  rm -f "$old"
done

echo "backup written: $OUT"
