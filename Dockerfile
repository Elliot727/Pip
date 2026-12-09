# syntax=docker/dockerfile:1
# Multi-stage: static SvelteKit UI + one Go binary behind Caddy on :80.
# Same-origin /api so the browser does not need VITE_API_URL.
# SQLite path is PIP_DB (default /data/pip.db). Mount a volume on /data.

FROM node:22-bookworm-slim AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.25-bookworm AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ENV CGO_ENABLED=0
ARG VERSION=dev
RUN go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /pip ./cmd

FROM caddy:2-alpine
COPY --from=backend /pip /usr/local/bin/pip
COPY --from=frontend /src/frontend/build /srv
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY deploy/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENV PIP_DB=/data/pip.db
VOLUME /data
EXPOSE 80
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=8 \
	CMD wget -qO- http://127.0.0.1/health | grep -q '"status":"ok"' || exit 1
ENTRYPOINT ["/entrypoint.sh"]
