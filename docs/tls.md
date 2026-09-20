# TLS / reverse proxy

Prod's reverse proxy is Caddy (`Caddyfile` at repo root), not nginx+certbot.
Compose service key is still `nginx` (see the comment in
`docker-compose.prod.yml`) so the override mechanism didn't need touching —
only the image and mounts under that key changed.

## Why this replaced nginx+certbot

The old setup (`nginx/nginx.prod.conf` + `deploy/renew-certs.sh` on a
`0 3,15 * * *` cron) stopped the nginx container, ran `certbot renew
--standalone` on port 80, then started nginx again — **unconditionally,
twice a day, even on the days nothing needed renewing**. Two problems: the
proxy (and every domain behind it) went down for the duration of that dance
every single time, and the script had no error handling — if the `docker
run` step ever failed (image pull hiccup, `docker-prune.sh`'s
`system prune -a -f` had already evicted the cached `certbot/certbot`
image), the `start nginx` line never ran and the site stayed down until the
next cron fire 12 hours later. This is what looked like the SSL cert
"randomly breaking."

Caddy issues and renews certs from inside its own process, reloads
in-place, and never needs the proxy container stopped. There is no cron job
for this anymore — the `0 3,15 * * *` crontab line was removed on the VPS.

## Client IP headers

The API rate-limits login, register and inquiries per client IP. It gets that
IP from chi's `RealIP` middleware, which trusts `True-Client-IP`, then
`X-Real-IP`, then `X-Forwarded-For`, so Caddy has to overwrite all three with
the real peer on every proxied hop or a client can rotate a spoofed header to
dodge the limit. The `(client_ip)` snippet at the top of the `Caddyfile` does
that; `import client_ip` in any new `reverse_proxy` block. Overwriting only
`X-Forwarded-For` was the gap after the nginx to Caddy move (nginx also set
`X-Real-IP`). `sh deploy/test-caddyfile.sh` checks it against the real file
(runs in CI, needs docker).

Only a `Caddyfile` change on `main` reaches the live proxy: prod's Caddy mounts
`/root/farhaven/Caddyfile`, and `deploy.sh` recreates it only for a prod
deploy. A push to `dev` can't exercise a `Caddyfile` change on staging.

## Adding a new domain

1. DNS `A` record → the VPS IP.
2. Add a site block to `Caddyfile` (same shape as the existing ones — see
   the file for the routing pattern per backend).
3. Recreate the proxy: `docker compose -f docker-compose.yml -f
   docker-compose.prod.yml up -d nginx` (service key `nginx`, image Caddy).
   It requests the cert on startup, no separate step.

## Leftovers kept for reference, not wired to anything

- `deploy/certbot-conf/` on the VPS — the old cert material. Not read by
  anything anymore; left alone rather than deleted since it's real
  (if stale) data, not code.
- `nginx/nginx.conf` (dev) is untouched — local dev never did TLS/certbot,
  so it wasn't part of this problem and still runs plain nginx.
