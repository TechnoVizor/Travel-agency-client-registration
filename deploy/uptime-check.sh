#!/bin/sh
# Cron/systemd-timer target on the VPS (see docs/monitoring.md for install
# instructions). Hits the public health endpoint and site root; on failure,
# sends a Telegram alert. Meant to run every few minutes from the VPS
# itself, checking the public https://farhaven.cloud path (through nginx +
# TLS, not the internal docker network) so it catches the same failures a
# real visitor would hit.
#
# State file avoids repeat-alerting every run while still down - only fires
# on the transition from up -> down, and once more on down -> up.
set -eu

URL="${URL:-https://farhaven.cloud/api/v1/healthz}"
STATE_FILE="${STATE_FILE:-/tmp/farhaven-uptime.state}"
TELEGRAM_BOT_TOKEN="${TELEGRAM_BOT_TOKEN:?set TELEGRAM_BOT_TOKEN in the environment/crontab}"
TELEGRAM_CHAT_ID="${TELEGRAM_CHAT_ID:?set TELEGRAM_CHAT_ID in the environment/crontab}"

send_telegram() {
  message="$1"
  curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
    -d "chat_id=${TELEGRAM_CHAT_ID}" \
    --data-urlencode "text=${message}" \
    -o /dev/null
}

code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$URL" || echo "000")"
prev="$(cat "$STATE_FILE" 2>/dev/null || echo "up")"

if [ "$code" = "200" ]; then
  if [ "$prev" = "down" ]; then
    send_telegram "✅ farhaven.cloud is back up ($URL -> $code)"
  fi
  echo "up" > "$STATE_FILE"
else
  if [ "$prev" != "down" ]; then
    send_telegram "🔴 farhaven.cloud health check failed: $URL -> HTTP $code"
  fi
  echo "down" > "$STATE_FILE"
fi
