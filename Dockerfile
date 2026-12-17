# syntax=docker/dockerfile:1
# Multi-stage: static SvelteKit UI + one Go binary behind Caddy on :8000.
# Same-origin /api so the browser does not need VITE_API_URL.
# SQLite path is PIP_DB (default /data/pip.db). Mount a volume on /data.
# Pin minor tags. To pin a digest instead: docker pull the tag, then
#   FROM node:22.24-bookworm-slim@sha256:…

FROM node:22.24-bookworm-slim AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.25.14-bookworm AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ENV CGO_ENABLED=0
ARG VERSION=dev
RUN go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /pip ./cmd

FROM caddy:2.11-alpine
COPY --from=backend /pip /usr/local/bin/pip
COPY --from=frontend /src/frontend/build /srv
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY deploy/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh \
	&& addgroup -S pip \
	&& adduser -S -D -H -G pip pip \
	&& mkdir -p /data \
	&& chown pip:pip /data
ENV PIP_DB=/data/pip.db
ENV HOME=/tmp
ENV XDG_CONFIG_HOME=/tmp/caddy-config
ENV XDG_DATA_HOME=/tmp/caddy-data
VOLUME /data
EXPOSE 8000
USER pip
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=8 \
	CMD wget -qO- http://127.0.0.1:8000/health | grep -q '"status":"ok"' || exit 1
ENTRYPOINT ["/entrypoint.sh"]
