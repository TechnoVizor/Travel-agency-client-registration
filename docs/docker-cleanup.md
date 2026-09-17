# Docker disk cleanup (production)

Every build/deploy on the VPS (`docker compose up --build`, image rebuilds
for `admin` after `adminpanel` changes, staging redeploys) leaves the old
image layers behind. Left alone, `/var/lib/docker` grows unbounded until the
disk fills. `deploy/docker-prune.sh` reclaims that space on a schedule.

## What runs

`deploy/docker-prune.sh`: `docker system prune -a -f`. Deliberately **no
`--volumes`** — this removes stopped containers, unused networks,
dangling/unused images, and build cache, but never touches named volumes
(`travel-agency-db-1`'s data, `api-uploads`, `admin-uploads`,
`deploy/certbot-conf`). A currently-running container's image is always
"in use" and survives the prune, so this can't take prod down or lose data —
worst case is a slower next `--build` because a cache/image has to be
re-pulled or rebuilt.

## Install (on the VPS, one-time)

Every 12 hours, via cron:

```
crontab -e
```

add:

```
0 */12 * * * cd /path/to/travel-agency-project && ./deploy/docker-prune.sh >> /var/log/farhaven-docker-prune.log 2>&1
```

## Verifying it works

```
docker system df                  # note reclaimable space before
./deploy/docker-prune.sh
docker system df                  # reclaimable space should drop; running
                                   # containers/volumes unaffected
docker compose ps                 # stack still up throughout
```
