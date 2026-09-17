#!/bin/sh
# Cron/systemd-timer target on the VPS (see docs/backups.md for install
# instructions). Dumps the prod Postgres, keeps the last $KEEP dumps, deletes
# older ones. Local-disk retention only, no off-site copy - see
# docs/backups.md for why that's a documented, deliberate scope limit.
set -eu

cd "$(dirname "$0")/.."

BACKUP_DIR="${BACKUP_DIR:-$(pwd)/deploy/backups}"
KEEP="${KEEP:-14}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT="$BACKUP_DIR/travel_agency-$STAMP.sql.gz"

mkdir -p "$BACKUP_DIR"

# pg_dump runs inside the existing db container so it always matches the
# server's own Postgres version - no separate pg_dump binary/version to keep
# in sync on the host.
docker exec travel-agency-db-1 pg_dump -U travel -d travel_agency --no-owner | gzip > "$OUT.tmp"
mv "$OUT.tmp" "$OUT"

# Delete all but the $KEEP newest dumps.
ls -1t "$BACKUP_DIR"/travel_agency-*.sql.gz 2>/dev/null | tail -n "+$((KEEP + 1))" | while read -r old; do
  rm -f "$old"
done

echo "backup written: $OUT"
