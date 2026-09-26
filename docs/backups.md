# Postgres backups (production)

Nightly `pg_dump` of the prod database, kept as gzipped SQL, rotated on
disk. Local-disk-only by design for now (see "Known gap" below) — this
covers "an admin fat-fingered a delete" or "a bad migration", not "the VPS
itself is destroyed."

## What runs

`deploy/backup-db.sh`: dumps `travel_agency` from the running
`travel-agency-db-1` container (`pg_dump` inside the container, so it always
matches the server's own Postgres version), checks the dump
ended cleanly, gzips it into `deploy/backups/travel_agency-<UTC timestamp>.sql.gz`,
then deletes all but the newest `$KEEP` dumps (default 14 — matches a nightly
cadence to two weeks of history). A failed or cut-off dump exits non-zero and
leaves the existing dumps alone (no rotation happens before a good dump
exists). `deploy/backups/` is gitignored — dumps contain real client data and
never belong in the repo.

## Install (on the VPS, one-time)

Nightly at 03:15 server time, via cron:

```
crontab -e
```

add:

```
15 3 * * * cd /path/to/travel-agency-project && ./deploy/backup-db.sh >> /var/log/farhaven-backup.log 2>&1
```

(Adjust `KEEP=<n>` as an env prefix on that line if 14 days isn't the right
retention.)

Weekly proof that the newest dump restores (Sunday 04:00), same crontab:

```
0 4 * * 0 cd /path/to/travel-agency-project && ./deploy/verify-backup.sh >> /var/log/farhaven-backup.log 2>&1
```

## Restore

```
./deploy/restore-db.sh deploy/backups/travel_agency-<timestamp>.sql.gz
```

Destructive — prompts for a `yes` confirmation, then stops `api`/`admin` so
nothing writes mid-restore, drops and recreates the `public` schema, loads
the dump, and restarts `api`/`admin`. `db`/`nginx`/`web` are left running
throughout (nginx will 502 on `/api/`/`/admin/` for the few seconds the
restore takes; `web`'s own pages that don't call the API are unaffected).

## Verifying a backup is restorable

```
./deploy/verify-backup.sh [deploy/backups/travel_agency-<timestamp>.sql.gz]
```

Defaults to the newest dump. Loads it into a throwaway `postgres:16-alpine`
container (the real DB is never touched), then prints the table, tour and
client counts and exits non-zero if the schema or the seeded tours did not come
back. Takes about 10 seconds. A backup that was never restored is only a hope,
so it is also on the weekly cron above.

## Known gap

Backups are **local-disk only** — if the VPS's disk is lost, the backups
are lost with it. Off-site replication (rclone to S3/Backblaze or similar)
was deliberately deferred: it needs real credentials/bucket only the
project owner can provision. `deploy/backup-db.sh` writes to a single
`$BACKUP_DIR` on purpose so adding an `rclone copy "$BACKUP_DIR" remote:bucket`
line at the end of the script later is a small change, not a rewrite.
