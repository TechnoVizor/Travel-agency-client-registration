# Deploys (CD)

Work happens on `dev`, is tested on staging, and reaches production by merging
`dev` into `main`. Nobody logs into the server to deploy.

```
push to dev   ->  CI (backend, frontend, deploy.sh check)  ->  deploy  ->  https://staging.farhaven.cloud
push to main  ->  CI (same checks)                         ->  deploy  ->  https://farhaven.cloud
PR into main  ->  CI only, never deploys
```

Day to day:

1. Commit to `dev`. When CI is green (about 1.5 min) staging redeploys itself.
2. Click through `staging.farhaven.cloud`.
3. Happy? Merge `dev` into `main` (PR, or a fast-forward push). CI runs again on
   `main` and, if green, production redeploys itself.

Do not commit straight to `main`. If a hotfix ever has to go there, merge `main`
back into `dev` afterwards so the branches do not drift.

## How it works

- **`.github/workflows/ci.yml`, job `deploy`.** Runs after the three CI jobs, on a
  GitHub-hosted runner, only for pushes (and manual runs) on `dev` or `main`.
  It opens an SSH connection to `root@farhaven.cloud` with the key in the
  `DEPLOY_SSH_KEY` secret, checks the server against the pinned host key in
  `DEPLOY_KNOWN_HOSTS`, and sends one line: `<staging|prod> <commit sha>`. The
  sha is the exact commit CI just validated, not "whatever the branch is now".
- **The key can only run one script.** On the server, `/root/.ssh/authorized_keys`
  holds `command="sh /root/farhaven/deploy/deploy.sh",restrict ssh-ed25519 ...
  gh-actions-deploy`. Whatever the client asks for, the server runs
  `deploy.sh` with that text as its request. No shell, no port forwarding.
- **`deploy/deploy.sh`** validates the request (exactly two words, a known
  environment, a 40-character lowercase hex sha; `deploy/test-deploy.sh` checks
  this in CI), then, under a lock:
  1. `git fetch`, and refuses any sha that is not already on `origin/main`
     (prod) or `origin/dev` (staging). Dev code cannot reach production.
  2. `git checkout --detach <sha>` in that environment's checkout.
  3. `docker compose up -d --build --wait`. Images are built first and containers
     are swapped only if every build succeeded, so a broken build leaves the
     running release alone. `--wait` fails the deploy on an unhealthy container.
  4. Prod only, and only if `Caddyfile` changed: validates it, then recreates the
     proxy (see "Caddyfile" below).
  5. Calls `/api/v1/healthz` and `/` on the public URL from the server, retrying
     for a minute.
  Every start, success and failure is appended to `/var/log/farhaven-deploy.log`,
  and the same output streams into the GitHub Actions log.
- **Two checkouts on the VPS.** `/root/farhaven` is `main` and runs production,
  `/root/farhaven-staging` is `dev` and runs staging. One folder flipping between
  branches would swap files under the running prod stack (the Caddy container
  mounts `./Caddyfile` from it). The env file `.env.staging` stays in
  `/root/farhaven` and is referenced by absolute path.
- **Deploys never overlap.** The workflow allows one deploy per branch at a time
  (a newer push waits; an older push still waiting is dropped, since the newer
  commit contains it), and the server takes one shared `flock` for both
  environments, because a single Next build already fills the 4 GB box.
- **`CD_ENABLED`.** The `deploy` job only runs when the repo variable
  `CD_ENABLED` is `true`. Until then it shows as skipped, not failed. The
  bootstrap script sets it at the end.

## One-time setup

After the pull request that introduced this is merged into `main` and `dev` has
been synced with `main`, run from your machine (needs `gh auth login` done and
`ssh farhaven` working):

```
./deploy/bootstrap-cd.sh
```

Seven confirmed stages, each safe to re-run: preflight checks, fast-forward the
prod checkout, create the staging checkout, generate a fresh deploy key and pin
it in `authorized_keys` (backup kept as `authorized_keys.bak`), store
`DEPLOY_SSH_KEY` and `DEPLOY_KNOWN_HOSTS` in GitHub, prove the key is restricted
and do a first real staging deploy, then set `CD_ENABLED=true` and delete the
local copy of the private key. Re-running it also rotates the key.

## Rollback and redeploy

- **Roll back:** Actions, open the CI run of the last good commit, "Re-run all
  jobs". That deploys that exact sha again (it only has to still be on the
  branch). Or from the server: `./deploy/deploy.sh prod <sha>`.
- **Redeploy without a commit:** Actions, CI, "Run workflow", pick `dev` or `main`.
- **What a failure leaves behind:** if the build fails, the old release keeps
  running. If the new containers start but are unhealthy, they stay until you
  roll back or fix forward; there is no automatic rollback. GitHub emails the
  failed run.

## Known limits

- **Builds run on the VPS.** While a Next build runs, production can feel slower,
  same as a manual deploy always did. If it starts to hurt, build images in CI and
  push them to GHCR so the server only pulls.
- **`Caddyfile` is shared** by prod, staging and the Grafana host, and only prod
  deploys apply it. A change made on `dev` takes effect once it reaches `main`.
  Caddy mounts it as a single file that git replaces on checkout, so the
  container keeps seeing the old one; the deploy recreates the proxy (a few
  seconds) after validating the new file.
- **`deploy.sh` updates one deploy late.** The running script is always the copy
  in `/root/farhaven` (`main`), and git replaces it while it runs, so a change to
  the script applies from the next deploy.
- **No database backup before a prod deploy.** Take one by hand
  (`deploy/backup-db.sh`, see `docs/backups.md`) before a risky migration.
- **No approval gate for production.** Merging into `main` is the approval.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| `deploy` job shows as skipped | `CD_ENABLED` is not `true` (run the bootstrap) |
| `Host key verification failed` | The server was reinstalled; re-run bootstrap stage 5 |
| `Permission denied (publickey)` | The secret and `authorized_keys` disagree; re-run the bootstrap |
| `deploy: <sha> is not on origin/main` | That commit is not in the branch (force-push, or a run on another branch) |
| `another deploy held the lock for 30 minutes` | A deploy is stuck; check `ps` and `/var/log/farhaven-deploy.log` on the server |
| `git checkout` refuses "local changes would be overwritten" | Someone edited a tracked file on the server; commit it or `git checkout -- <file>` there |

## Server hardening (recommended, separate from CD)

sshd currently allows root login with a password (`PermitRootLogin yes`,
`PasswordAuthentication yes`) on a public port 22. Once you have confirmed key
login works from every machine you use, set `PasswordAuthentication no` and
`PermitRootLogin prohibit-password` in `/etc/ssh/sshd_config.d/`, reload sshd, and
test from a second terminal before closing the first.
