# Uptime monitoring (production)

A script on the VPS itself polls the public health endpoint every few
minutes and pushes a Telegram message on a state change (up→down or
down→up) — not on every run, so it doesn't spam the chat while an outage is
ongoing.

**Known limitation, by design tradeoff:** because the checker runs on the
same VPS it's checking, it cannot alert on the failure mode that matters
most — the whole VPS being down or unreachable (no cron runs at all). If
that's later a concern, add an external checker (e.g. UptimeRobot's free
tier hitting the same URL) alongside this one; it needs no server-side code,
just the URL. This script still earns its keep for the more common case:
container crashed, DB connection exhausted, disk full, TLS cert expired,
etc. — the API/app itself failing while the host stays up.

## What it checks

`https://farhaven.cloud/api/v1/healthz` (`deploy/uptime-check.sh`'s default
`$URL`) — the same route CI/local health checks use
(`backend/internal/httpapi/router.go`). Going through the public HTTPS URL
(not the internal docker network) means a failure here also catches nginx
being down, a bad cert, or a DNS problem — not just the API container
itself.

## One-time setup

1. Create a Telegram bot: message [@BotFather](https://t.me/BotFather),
   `/newbot`, follow the prompts — it hands back a token
   (`123456789:AAxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`).
2. Get your chat id: message your new bot anything first (bots can't
   message you until you've messaged them), then visit
   `https://api.telegram.org/bot<TOKEN>/getUpdates` in a browser — the
   `chat.id` field in the JSON response is what you need.
3. On the VPS, add both as a crontab env line (crontab supports leading
   `VAR=value` assignments, no separate secrets file needed since this
   isn't checked into git either way):

```
crontab -e
```

```
TELEGRAM_BOT_TOKEN=123456789:AAxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
TELEGRAM_CHAT_ID=987654321
*/5 * * * * cd /path/to/travel-agency-project && ./deploy/uptime-check.sh >> /var/log/farhaven-uptime.log 2>&1
```

Every 5 minutes is the default assumed cadence — adjust the `*/5` if you
want tighter/looser polling.

## Verifying it works

```
docker compose -f docker-compose.yml -f docker-compose.prod.yml stop nginx
./deploy/uptime-check.sh   # should send a 🔴 alert
docker compose -f docker-compose.yml -f docker-compose.prod.yml start nginx
./deploy/uptime-check.sh   # should send a ✅ recovery alert
```
