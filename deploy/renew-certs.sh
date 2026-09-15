#!/bin/sh
# Cron target (see deploy/.env.prod.example's neighbor doc / chat instructions
# for the crontab line). certbot renew only replaces a cert within 30 days of
# expiry, so this is a no-op most days - the nginx stop/start only causes a
# few seconds of real downtime on the days it actually renews.
set -e
cd "$(dirname "$0")/.."

docker compose -f docker-compose.yml -f docker-compose.prod.yml stop nginx
docker run --rm -p 80:80 \
  -v "$(pwd)/deploy/certbot-conf:/etc/letsencrypt" \
  certbot/certbot renew --standalone --quiet
docker compose -f docker-compose.yml -f docker-compose.prod.yml start nginx
