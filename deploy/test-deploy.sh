#!/bin/sh
# Runnable check for deploy/deploy.sh's request validation, the only part that
# faces untrusted input ($SSH_ORIGINAL_COMMAND). DEPLOY_CHECK_ONLY=1 makes the
# script stop right after validation, so no git, docker or lock is touched.
# Run: sh deploy/test-deploy.sh (CI runs it on every push).
set -u
cd "$(dirname "$0")" || exit 1

SHA=0123456789abcdef0123456789abcdef01234567
fail=0

# expect <ok|bad> <description> <request as it would arrive over SSH>
expect() {
  if DEPLOY_CHECK_ONLY=1 SSH_ORIGINAL_COMMAND="$3" sh ./deploy.sh >/dev/null 2>&1; then got=ok; else got=bad; fi
  if [ "$got" = "$1" ]; then echo "PASS $2"; else echo "FAIL $2 (wanted $1, got $got)"; fail=1; fi
}

expect ok  "prod + sha"       "prod $SHA"
expect ok  "staging + sha"    "staging $SHA"
expect bad "empty request"    ""
expect bad "env only"         "prod"
expect bad "unknown env"      "dev $SHA"
expect bad "short sha"        "prod 0123456"
expect bad "uppercase sha"    "prod 0123456789ABCDEF0123456789ABCDEF01234567"
expect bad "branch name"      "prod main"
expect bad "extra word"       "prod $SHA extra"
expect bad "chained command"  "prod $SHA; id"
# shellcheck disable=SC2016 # the single quotes are the point: a literal $(id)
expect bad "command subst"    'prod $(id)'
expect bad "plain shell cmd"  "ls -la"
expect bad "glob"             "prod *"

# Same two words as plain arguments (manual use on the server).
if DEPLOY_CHECK_ONLY=1 sh ./deploy.sh prod "$SHA" >/dev/null 2>&1; then echo "PASS args form"; else echo "FAIL args form"; fail=1; fi

exit "$fail"
