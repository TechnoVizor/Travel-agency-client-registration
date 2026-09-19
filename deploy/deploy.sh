#!/bin/sh
# Server-side deploy. GitHub Actions (the `deploy` job in .github/workflows/ci.yml)
# calls it over SSH after CI is green:
#     ssh root@farhaven.cloud "<staging|prod> <40-char commit sha>"
# The CI key in /root/.ssh/authorized_keys is pinned to this script, so it can do
# nothing else (installed by deploy/bootstrap-cd.sh):
#     command="sh /root/farhaven/deploy/deploy.sh",restrict ssh-ed25519 AAAA... gh-actions-deploy
# The request arrives in $SSH_ORIGINAL_COMMAND. By hand, pass the same two words
# as arguments: ./deploy/deploy.sh prod <sha>
#
# staging is built from /root/farhaven-staging (branch dev), prod from
# /root/farhaven (branch main). Only a commit that is already on the matching
# origin branch is accepted, so dev code can never be shipped to prod. Deploys
# never overlap (one shared flock): a single Next build already fills the 4 GB box.
# See docs/deploy.md.
set -eu

PROD_DIR="${PROD_DIR:-/root/farhaven}"
STAGING_DIR="${STAGING_DIR:-/root/farhaven-staging}"
LOG="${DEPLOY_LOG:-/var/log/farhaven-deploy.log}"
LOCK="${DEPLOY_LOCK:-/var/lock/farhaven-deploy.lock}"

die() { echo "deploy: $*" >&2; exit 1; }
log() { printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*" | tee -a "$LOG"; }

# The only untrusted input is the request string, so validate it strictly:
# exactly two words, a known environment and a full lowercase hex sha.
parse_args() {
  set -f # no globbing while splitting
  # shellcheck disable=SC2086
  set -- ${SSH_ORIGINAL_COMMAND:-$*}
  [ "$#" -eq 2 ] || die "usage: deploy.sh <staging|prod> <40-char commit sha>"
  case "$1" in
    staging | prod) ENV_NAME=$1 ;;
    *) die "unknown environment: $1" ;;
  esac
  case "$2" in
    *[!0-9a-f]*) die "sha must be lowercase hex" ;;
  esac
  [ "${#2}" -eq 40 ] || die "sha must be 40 characters"
  SHA=$2
}

# Everything lives in main() and is only run at the very end: git replaces
# deploy/deploy.sh itself when it checks out the new commit, and sh must have
# read the whole script before that happens.
main() {
  parse_args "$@"
  [ -z "${DEPLOY_CHECK_ONLY:-}" ] || { echo "ok $ENV_NAME $SHA"; exit 0; }

  # shellcheck disable=SC2154 # rc is assigned inside the trap body itself
  trap 'rc=$?; [ "$rc" -eq 0 ] || log "$ENV_NAME $SHA FAILED (exit $rc)"' EXIT
  exec 9>"$LOCK"
  flock -w 1800 9 || die "another deploy held the lock for 30 minutes"

  case "$ENV_NAME" in
    prod)
      DIR=$PROD_DIR
      BRANCH=main
      URL=https://farhaven.cloud
      COMPOSE="docker compose -f docker-compose.yml -f docker-compose.prod.yml"
      ;;
    staging)
      DIR=$STAGING_DIR
      BRANCH=dev
      URL=https://staging.farhaven.cloud
      COMPOSE="docker compose -f docker-compose.staging.yml --env-file $PROD_DIR/.env.staging -p travel-agency-staging"
      ;;
  esac

  cd "$DIR"
  git fetch -q --prune origin
  git merge-base --is-ancestor "$SHA" "origin/$BRANCH" ||
    die "$SHA is not on origin/$BRANCH, refusing to deploy it to $ENV_NAME"
  OLD=$(git rev-parse HEAD)
  git checkout -q --detach "$SHA"
  log "$ENV_NAME deploying $SHA (was $OLD)"

  # Builds first, then swaps containers only if every image built, so a broken
  # build leaves the running release untouched. --wait fails on unhealthy.
  $COMPOSE up -d --build --wait --wait-timeout 300

  # Caddy mounts ./Caddyfile as a single file; git replaced it (new inode), so
  # the running container still sees the old one. Recreate it, but only after
  # the new file validates so a typo cannot take the proxy down.
  if [ "$ENV_NAME" = prod ] && ! git diff --quiet "$OLD" "$SHA" -- Caddyfile; then
    docker run --rm -v "$DIR/Caddyfile:/etc/caddy/Caddyfile:ro" caddy:2-alpine \
      caddy validate --config /etc/caddy/Caddyfile
    $COMPOSE up -d --force-recreate --no-deps nginx
  fi

  # Public URL from the server itself, i.e. through Caddy, like a visitor.
  i=0
  until curl -fsS -o /dev/null --max-time 5 "$URL/api/v1/healthz"; do
    i=$((i + 1))
    [ "$i" -lt 12 ] || die "$URL/api/v1/healthz not OK after 60s"
    sleep 5
  done
  curl -fsS -o /dev/null --max-time 10 "$URL/" || die "$URL/ not OK"

  log "$ENV_NAME deployed $SHA"
}

main "$@"
exit
