#!/bin/sh
# Cron target on the VPS (see docs/docker-cleanup.md for install
# instructions). Reclaims disk from stopped containers, dangling/unused
# images, unused networks and build cache. Deliberately does NOT pass
# --volumes: named volumes (db data, api/admin uploads, certbot-conf) are
# never touched, so this can't delete real data - only things Docker can
# rebuild or re-pull on its own.
set -eu

docker system prune -a -f
