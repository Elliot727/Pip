.PHONY: install dev backend frontend frontend-host build build-calibrate clean \
	calibrate calibrate-quick calibrate-full

install:
	cd frontend && npm install

backend: build-server
	caffeinate -dims ./bin/pip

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
	caffeinate -dims ./bin/calibrate -reset -n 150 -rollout -workers 8

# Fast smoke (light search, no rollout)
calibrate-quick: build-calibrate
	caffeinate -dims ./bin/calibrate -reset -quick -workers 8

# Heavy sample (2× scale)
calibrate-full: build-calibrate
	caffeinate -dims ./bin/calibrate -reset -n 300 -rollout -workers 8

clean:
	rm -rf bin frontend/build frontend/.svelte-kit
