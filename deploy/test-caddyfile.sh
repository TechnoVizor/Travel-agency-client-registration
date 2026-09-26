#!/bin/sh
# Runnable check for the Caddyfile's client-IP trust boundary. The API keys its
# per-IP rate limits (login, register, inquiries) on r.RemoteAddr after chi's
# RealIP, which prefers True-Client-IP, then X-Real-IP, then X-Forwarded-For.
# Whatever Caddy forwards for those three is what the limiter trusts, so Caddy
# must replace all of them with the real peer address, otherwise a client can
# rotate a spoofed one per request and never hit the limit.
# Runs the real Caddyfile (plain HTTP, no ACME) in front of a stub upstream that
# echoes the three headers it received. Needs docker and curl.
# Run: sh deploy/test-caddyfile.sh (CI runs it on every push).
set -u
export MSYS_NO_PATHCONV=1 # Git Bash on Windows would rewrite /tmp/... inside the docker args
cd "$(dirname "$0")/.." || exit 1

IMG=caddy:2-alpine
NET=caddytest$$
PORT=${CADDY_TEST_PORT:-18088}
fail=0
trap 'docker rm -f "$NET-up" "$NET-front" >/dev/null 2>&1; docker network rm "$NET" >/dev/null 2>&1' EXIT

# run_caddy <container> <Caddyfile text> [extra docker args]. The config goes in
# as an env var, so there are no bind mounts to get wrong across hosts.
run_caddy() {
  name=$1 cfg=$2
  shift 2
  docker run -d --name "$name" --network "$NET" -e CFG="$cfg" "$@" "$IMG" \
    sh -c 'printf "%s\n" "$CFG" > /tmp/Caddyfile && exec caddy run --config /tmp/Caddyfile --adapter caddyfile' >/dev/null
}

UP='{
	auto_https off
}
:8080 {
	respond "{http.request.header.True-Client-IP}|{http.request.header.X-Real-IP}|{http.request.header.X-Forwarded-For}"
}'

# The real file with every site address forced to plain HTTP (no cert issuance).
FRONT="{
	auto_https off
}
$(sed -E '/^[a-z]/ s#[a-z][a-z.]*[a-z]#http://&#g' Caddyfile)"

docker network create "$NET" >/dev/null || exit 1
run_caddy "$NET-up" "$UP" --network-alias api --network-alias staging-api || exit 1
run_caddy "$NET-front" "$FRONT" -p "$PORT:80" || exit 1

# probe <host>: what the upstream received for a request that lies in all three headers.
probe() {
  curl -sS --max-time 3 -H "Host: $1" -H 'True-Client-IP: 6.6.6.6' -H 'X-Real-IP: 7.7.7.7' \
    -H 'X-Forwarded-For: 8.8.8.8' "http://127.0.0.1:$PORT/api/v1/healthz"
}

i=0
until out=$(probe farhaven.cloud 2>/dev/null) && [ -n "$out" ]; do
  i=$((i + 1))
  if [ "$i" -ge 30 ]; then
    echo "FAIL caddy did not come up"
    docker logs "$NET-front" 2>&1 | tail -20
    exit 1
  fi
  sleep 1
done

# check <host>: True-Client-IP must be gone, X-Real-IP and X-Forwarded-For must both be the peer.
check() {
  out=$(probe "$1") || { echo "FAIL $1 request failed"; fail=1; return; }
  tc=${out%%"|"*}
  rest=${out#*"|"}
  xr=${rest%%"|"*}
  xff=${rest#*"|"}
  if [ -z "$tc" ] && [ -n "$xr" ] && [ "$xr" = "$xff" ] && [ "$xr" != 7.7.7.7 ] && [ "$xff" != 8.8.8.8 ]; then
    echo "PASS $1 spoofed client-IP headers replaced (peer $xr)"
  else
    echo "FAIL $1 spoofed headers reach the API (True-Client-IP='$tc' X-Real-IP='$xr' X-Forwarded-For='$xff')"
    fail=1
  fi
}

check farhaven.cloud
check staging.farhaven.cloud

# Both app sites send the baseline security headers and never advertise the framework.
# (dashboard.* proxies to Grafana, which the stub upstream does not stand in for; it
# imports the same snippet.) Uses the API path: the stub answers only that upstream.
for h in farhaven.cloud staging.farhaven.cloud; do
  hdrs=$(curl -sSI --max-time 3 -H "Host: $h" "http://127.0.0.1:$PORT/api/v1/healthz" 2>/dev/null | tr -d '\r')
  if echo "$hdrs" | grep -qi '^strict-transport-security:' && echo "$hdrs" | grep -qi '^x-content-type-options: nosniff' \
    && echo "$hdrs" | grep -qi '^x-frame-options:' && echo "$hdrs" | grep -qi '^referrer-policy:' \
    && ! echo "$hdrs" | grep -qi '^x-powered-by:'; then
    echo "PASS $h sends security headers"
  else
    echo "FAIL $h security headers missing or X-Powered-By present"
    fail=1
  fi
done

# www serves no site of its own: it must 301 to the apex, keeping path and query.
got=$(curl -sS --max-time 3 -o /dev/null -w '%{http_code} %{redirect_url}' -H 'Host: www.farhaven.cloud' \
  "http://127.0.0.1:$PORT/tours/x?a=1")
if [ "$got" = "301 https://farhaven.cloud/tours/x?a=1" ]; then
  echo "PASS www.farhaven.cloud redirects to the apex ($got)"
else
  echo "FAIL www.farhaven.cloud redirect ($got)"
  fail=1
fi

exit "$fail"
