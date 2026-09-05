# Farhaven Travel Agency

Small-group trip booking site: marketing pages, client registration/login, a
REST API, and a back-office admin panel.

![Farhaven homepage](docs/screenshot.png)

## Stack

Next.js (React) · Go (chi, GORM) · PostgreSQL · GoAdmin · Docker Compose · nginx

## Run it

```bash
docker compose up --build
```

| Service | URL |
|---|---|
| Site | http://localhost:3000 (or http://localhost via nginx) |
| API | http://localhost:8080/api/v1 |
| Admin | http://localhost:9033/admin (`admin` / `admin` - dev only, change for any real deploy) |

The API auto-migrates and seeds the catalog (tours, experiences, journal) on start.
With `SEED_DEMO_CLIENT=1` (set in the dev compose) it also seeds a demo login,
`jamie@example.com` / `traveler123`. Leave that var unset in production, and set a
strong `JWT_SECRET`.

**Frontend dev with hot reload** (no rebuild per edit):
```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up
```

## Layout

```
frontend/   Next.js site — Home, Destinations, Tours, Register, Login, Journal, About, Contact
backend/
  cmd/api/    REST API           → :8080
  cmd/admin/  GoAdmin back-office → :9033
  migrations/ DB schema + seed
nginx/      reverse proxy (single :80 entry point)
```

## API

Base path `/api/v1`.

| Method | Path | |
|---|---|---|
| POST | `/auth/register` | Register, returns a JWT |
| POST | `/auth/login` | Log in, returns a JWT |
| GET | `/auth/me` | Current client (Bearer token) |
| GET | `/tours`, `/tours/{slug}` | Catalog |
| GET | `/experiences`, `/journal` | Catalog |
| POST | `/inquiries` | Contact form |

## Tests

```bash
make test-all   # backend vet + tests, frontend lint + build
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the branch model, local setup, and the
graphify hook.
