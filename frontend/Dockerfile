# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

FROM node:22-bookworm-slim AS build
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# NEXT_PUBLIC_* is inlined into the client bundle at build time, so it must be
# set here, not just at runtime. Override per environment via build args.
ARG NEXT_PUBLIC_API_URL=http://localhost:8080
ARG NEXT_PUBLIC_ADMIN_URL=http://localhost:9033
# Public origin: canonical/hreflang/OpenGraph URLs, sitemap and JSON-LD are all
# built from it at build time. Must be non-empty (metadataBase does new URL()).
ARG NEXT_PUBLIC_SITE_URL=http://localhost:3000
# Empty = no Google Analytics (staging and dev). Only the prod compose sets it.
ARG NEXT_PUBLIC_GA_MEASUREMENT_ID=
# Sign In With Google client ID. Empty = the button is not rendered.
ARG NEXT_PUBLIC_GOOGLE_CLIENT_ID=
# Cloudflare Turnstile site key (public). Empty = no captcha widget on the forms.
ARG NEXT_PUBLIC_TURNSTILE_SITE_KEY=
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_ADMIN_URL=$NEXT_PUBLIC_ADMIN_URL
ENV NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL
ENV NEXT_PUBLIC_GA_MEASUREMENT_ID=$NEXT_PUBLIC_GA_MEASUREMENT_ID
ENV NEXT_PUBLIC_GOOGLE_CLIENT_ID=$NEXT_PUBLIC_GOOGLE_CLIENT_ID
ENV NEXT_PUBLIC_TURNSTILE_SITE_KEY=$NEXT_PUBLIC_TURNSTILE_SITE_KEY
RUN npm run build

FROM node:22-bookworm-slim AS runtime
WORKDIR /app
ENV NODE_ENV=production
# Docker sets HOSTNAME to the container ID for every container; Next's
# standalone server.js binds to $HOSTNAME instead of all interfaces, so
# without this override it listens on an address nothing inside the
# container (healthcheck included) can reach via 127.0.0.1.
ENV HOSTNAME=0.0.0.0
COPY --from=build /app/public ./public
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static

EXPOSE 3000
CMD ["node", "server.js"]
