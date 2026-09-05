# Contributing

## Branches

- `main` - integration branch, always deployable.
- `dev` - shared work-in-progress.
- Feature work goes on short-lived `feat/*` / `fix/*` / `chore/*` branches, opened as a PR, deleted after merge.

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
