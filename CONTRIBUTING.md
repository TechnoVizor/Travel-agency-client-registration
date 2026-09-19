# Contributing

## Branches

- `dev` - active development. Commit work directly to it. Every push that
  passes CI deploys to https://staging.farhaven.cloud.
- `main` - production. Updated only by merging `dev` into it (PR or
  fast-forward merge), never by committing to it directly. Every push that
  passes CI deploys to https://farhaven.cloud.

Flow: work on `dev`, check it on staging, and only when it looks right merge
`dev` into `main`. How the deploys work, the one-time setup and rollback are in
[docs/deploy.md](docs/deploy.md).

## Local setup

```bash
cp backend/.env.example backend/.env      # adjust as needed
docker compose up --build                 # full stack
# or, frontend + api with hot reload:
docker compose -f docker-compose.yml -f docker-compose.dev.yml up
```

## Checks before pushing

```bash
make test-all          # backend vet + tests, frontend lint + build
```

The bookings/auth/currency handler tests need a real Postgres and skip
silently without one - point `TEST_DATABASE_URL` at one, or just have the
dev stack (`docker compose … up`) running; they use the same DB and always
roll back their own transaction.

Optional, needs a running stack (`docker compose … up`) and a one-time
`npm --prefix e2e install && npm --prefix e2e run setup`:

```bash
make e2e               # browser smoke sweep, all routes × light/dark + scroll
make e2e-booking       # register -> reserve -> cancel, against a real client/booking
```

## Line endings

`.gitattributes` forces LF for all text files on every OS. If your editor keeps
re-flagging files as modified with an empty diff, refresh the working tree once:

```bash
git rm -r --cached . && git reset --hard
```

## Knowledge graph (graphify)

`graphify-out/` is a generated code graph, git-ignored. A post-commit hook keeps
it current. Run once per clone:

```bash
uv tool install graphifyy      # or: pipx install graphifyy
graphify hook install          # installs .git/hooks/post-commit + post-checkout
```

Skip a rebuild on a commit with `GRAPHIFY_SKIP_HOOK=1 git commit ...`.
