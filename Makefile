.PHONY: install dev backend frontend frontend-host build build-calibrate clean \
	calibrate calibrate-quick calibrate-full test fmt vet check test-long \
	precheck backup fuzz slowtests caddy-check cover fixture lint race

# caffeinate is macOS-only. Use it when present so sleep is prevented,
# and run the command directly everywhere else.
CAFFEINATE := $(shell command -v caffeinate >/dev/null 2>&1 && echo caffeinate -dims)

install:
	cd frontend && npm install

DATABASE_URL ?= postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable
export DATABASE_URL

backend: build-server
	$(CAFFEINATE) ./bin/pip

# Local only: http://localhost:5173
frontend:
	cd frontend && npm run dev -- --host

build-server:
	cd backend && go build -o ../bin/pip ./cmd

build: build-server
	cd frontend && npm run build

# Always recompile calibrate from current sources before running
# (go build is cheap when nothing changed; never reuses a stale binary).
build-calibrate:
	@mkdir -p bin
	cd backend && go build -o ../bin/calibrate ./cmd/calibrate

# Glicko-2: full-strength bots, explicit ladder table, all ladder bots
calibrate: build-calibrate
	$(CAFFEINATE) ./bin/calibrate -reset -n 150 -rollout -workers 8

# Fast smoke (light search, no rollout)
calibrate-quick: build-calibrate
	$(CAFFEINATE) ./bin/calibrate -reset -quick -workers 8

# Cubeful money or 7-pt Crawford: same -n, does not replace cubeless priors.
# ./bin/calibrate -reset -n 150 -rollout -cube
# ./bin/calibrate -reset -n 150 -rollout -match 7

# Heavy sample (2× scale)
calibrate-full: build-calibrate
	$(CAFFEINATE) ./bin/calibrate -reset -n 300 -rollout -workers 8

clean:
	rm -rf bin frontend/build frontend/.svelte-kit

# Short suite: same Go tests as CI, plus frontend vitest.
test:
	cd backend && go test -short ./...
	cd frontend && npm test

fmt:
	gofmt -w backend

vet:
	cd backend && go vet ./...

# golangci-lint + ESLint on new code vs origin/main (PIP-174). Never a full go test.
GOLANGCI_NEW_FROM ?= origin/main
lint:
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "make lint: install golangci-lint (https://golangci-lint.run)"; \
		exit 1; \
	}
	cd backend && golangci-lint run --new-from-rev=$(GOLANGCI_NEW_FROM)
	cd frontend && ESLINT_PLUGIN_DIFF_COMMIT=$(GOLANGCI_NEW_FROM) npm run lint

# Race detector. Default is game+api: full ./... under -race fails bg ply timing tests.
RACE_PKGS ?= ./internal/game/... ./internal/api/...
race:
	cd backend && go test -race -short $(RACE_PKGS)

# gofmt -l, lint, go vet, go test -short, svelte-check, vitest. Never a full go test.
check: lint
	@files=$$(gofmt -l backend); \
	if [ -n "$$files" ]; then \
		echo "gofmt needed:"; \
		echo "$$files"; \
		exit 1; \
	fi
	cd backend && go vet ./...
	cd backend && go test -short ./...
	cd frontend && npm run check
	cd frontend && npm test

# Long backend suite: PIP_LONG_TESTS=1 go test -timeout 20m ./...
test-long:
	cd backend && PIP_LONG_TESTS=1 go test -timeout 20m ./...

precheck:
	bash scripts/precheck.sh

# Timestamped SQL dump of PostgreSQL (override with -url/-out/-keep).
backup:
	cd backend && go run ./cmd/backup

# Parser fuzz for XGID, gamelog, .mat, and XG text (PIP-173).
# Override with make fuzz FUZZTIME=60s.
FUZZTIME ?= 30s
fuzz:
	cd backend && go test -run '^$$' -fuzz=FuzzParseXGID -fuzztime=$(FUZZTIME) ./internal/bg/
	cd backend && go test -run '^$$' -fuzz=FuzzGamelogDecode -fuzztime=$(FUZZTIME) ./internal/gamelog/
	cd backend && go test -run '^$$' -fuzz=FuzzMatParse -fuzztime=$(FUZZTIME) ./internal/mat/
	cd backend && go test -run '^$$' -fuzz=FuzzImportXG -fuzztime=$(FUZZTIME) ./internal/game/

# Tests slower than 500ms from go test -short -json (PIP-190).
slowtests:
	cd backend && go test -short -json ./... | python3 ../scripts/slowtests.py

# Validate deploy/Caddyfile in the same image the Dockerfile uses (PIP-197).
caddy-check:
	@if ! command -v docker >/dev/null 2>&1; then \
		echo "make caddy-check: docker not found; skip"; \
	else \
		docker run --rm -v "$(CURDIR)/deploy/Caddyfile:/etc/caddy/Caddyfile:ro" \
			caddy:2-alpine validate --config /etc/caddy/Caddyfile --adapter caddyfile; \
	fi

# Go coverage vs backend/coverage-floors.txt (PIP-189). Always -short.
cover:
	bash scripts/check-coverage.sh

# Deterministic PostgreSQL fixture for local runs and agent swarms (PIP-140).
# Requires DATABASE_URL (compose: postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable).
fixture:
	cd backend && go run ./cmd/fixturedb
