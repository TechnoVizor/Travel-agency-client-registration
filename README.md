# Travel Agency — Client Registration

Full-stack build of the **Farhaven Travel** design: a marketing site with a client
registration flow, a REST API, and a back-office admin panel.

> Institute project — "travel agency client registration is a project for the institute
> that will help improve ready-made solutions."

## Stack

| Layer      | Technology                                             |
|------------|--------------------------------------------------------|
| Frontend   | Next.js 15 (App Router), React 19, Tailwind CSS v4, shadcn/ui |
| API        | Go 1.23, chi router, GORM                              |
| Admin      | GoAdmin (`GoAdminGroup/go-admin`)                      |
| Database   | PostgreSQL 16                                          |
| Dev/deploy | Docker Compose                                         |

## Layout

```
travel-agency-project/
├── frontend/          Next.js site (7 screens: Home, Destinations, Register,
│                      Login, News, About, Contact)
├── backend/
│   ├── cmd/api/       REST API            → :8080
│   ├── cmd/admin/     GoAdmin back-office → :9033
│   ├── internal/      models, db, auth, http handlers, admin tables
│   └── migrations/    GoAdmin system tables
├── docker-compose.yml db + api + admin + web
└── Makefile
```

## Quick start (Docker)

```bash
cp backend/.env.example backend/.env
docker compose up --build
```

| Service | URL                              |
|---------|----------------------------------|
| Web     | http://localhost:3000            |
| API     | http://localhost:8080/api/v1     |
| Admin   | http://localhost:9033/admin (`admin` / `admin`) |
| DB      | `postgres://travel:travel@localhost:5432/travel_agency` |

The API auto-migrates and seeds the catalog (tours, experiences, journal, preference keys)
on start.

## Local development

Prerequisites: Go 1.23+, Node 20+, a running PostgreSQL (or `docker compose up db`).

```bash
# API
cd backend
cp .env.example .env
go run ./cmd/api

# Admin
go run ./cmd/admin

# Frontend
cd frontend
cp .env.local.example .env.local
npm install
npm run dev
```

## API

Base path `/api/v1`.

| Method | Path              | Description                        |
|--------|-------------------|------------------------------------|
| POST   | `/auth/register`  | Register a client, returns a JWT   |
| POST   | `/auth/login`     | Log in, returns a JWT              |
| GET    | `/auth/me`        | Current client (Bearer token)      |
| GET    | `/tours`          | List tours                         |
| GET    | `/tours/{slug}`   | One tour                           |
| GET    | `/experiences`    | List experiences                   |
| GET    | `/journal`        | List journal posts                 |
| POST   | `/inquiries`      | Submit a contact inquiry           |
| GET    | `/healthz`        | Liveness probe                     |

## Tests

```bash
cd backend  && go vet ./... && go test ./...
cd frontend && npm run lint && npm run build
```
