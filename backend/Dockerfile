# syntax=docker/dockerfile:1

FROM golang:1.23-bookworm AS build
WORKDIR /src

ENV CGO_ENABLED=0

# go.mod + go.sum are both committed, so the module graph is pinned:
# download and verify against the checksums, never mutate them at build time.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go build -trimpath -o /out/api   ./cmd/api
RUN go build -trimpath -o /out/admin ./cmd/admin

FROM alpine:3.20 AS runtime
WORKDIR /app

RUN apk add --no-cache ca-certificates postgresql-client tzdata

COPY --from=build /out/api   /app/api
COPY --from=build /out/admin /app/admin
COPY migrations /app/migrations
COPY entrypoint-admin.sh /app/entrypoint-admin.sh
RUN chmod +x /app/entrypoint-admin.sh

EXPOSE 8080 9033
CMD ["/app/api"]
