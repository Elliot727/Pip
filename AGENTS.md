# Pip — agent map

Pip is a desktop-only backgammon trainer (not multiplayer). A thin SvelteKit UI talks HTTP/JSON to a Go API (`github.com/Elliot727/pip-backend`). Rules, search, cube, openings, and ratings live in Go; the board only highlights destinations the server returns. History and ratings are SQLite at `~/.pip/pip.db` (`PIP_DB` overrides). Production is a static SvelteKit build plus one Go binary behind Caddy on one origin.

## Layout

- `backend/` — Go module
- `frontend/` — SvelteKit + TypeScript (Vite proxies `/api` and `/health` to `:8080`)
- `deploy/` — Caddyfile and container entrypoint
- `Dockerfile`, `docker-compose.yml` — same-origin image
- `Makefile` — local run/build/calibrate. There is no `make check` yet (PIP-52)
- `.github/workflows/ci.yml` — jobs `backend` and `frontend`
- `go.work` — workspace; `README.md` / `IDEA.md` — product docs (PIP-52 also edits them)

## backend/internal

- `bg` — rules, board, XGID, cubeless eval, 0–4 ply search, rollouts, cube, MET, openings, bot ladder
- `game` — live sessions (`session.go`), match/cube, `.mat`/XG import, gamelog events
- `gamelog` — versioned binary log (PIP1; v5 cube/match, v6 cube grades)
- `api` — HTTP handlers; every route is registered in `server.go`
- `db` — SQLite: games, ratings, quiz bank and history
- `rating` — Glicko-2 for humans, bots, and quiz
- `mat` — Jellyfish/GNU `.mat` parser
- `quizindex` — history decisions → quiz / blunder-bank positions

## backend/cmd

- `.` (`main.go`) — HTTP server on `:8080` (`PORT` overrides)
- `calibrate` — bot-vs-bot Glicko calibration
- `seedquiz` — generate ranked quiz bank from self-play
- `importquiz` — import JSONL quiz positions

## Frontend

- `src/routes/+page.svelte` — play, analyze, drill, spectator, history, ratings (~3360 lines; hottest UI file)
- `src/routes/quiz/` — ranked and saved-game quiz
- `src/routes/cube/` — cube-decision trainer
- `src/routes/openings/` — 15 money-play opening rolls
- `src/routes/+layout.svelte` — chrome, Inter, theme
- `src/lib/*.ts` — pure logic with vitest beside the module: `a11y`, `analytics`, `analyze`, `api`, `blunderBank`, `boardLogic`, `bots`, `coach`, `cube`, `cubeQuiz`, `fsrs`, `grades`, `historyRows`, `keyboard`, `liveGrade`, `liveResult`, `openings`, `packs`, `placeMenu`, `quiz`, `ratingChart`, `replay`, `themes` (`index.ts` is the `$lib` placeholder)
- `src/lib/components/` — `Board`, `HistoryPanel`, `AnalyzeMode`, `EquityGraph`, `RatingsPanel`, `BotPicker`, `ColorPicker`, `StylePicker`, `ThemePicker`, `PackPicker`
- `src/lib/assets/` — favicon

## Commands (match `.github/workflows/ci.yml`)

From `backend/`:

```
go build ./...
go vet ./...
go test -short ./...
```

From `frontend/`:

```
npm ci
npm test
npm run check
npm run build
```

Never `go test ./...` without `-short` (full suite ~10 minutes). Never `make test-long`. `make check` is not in the Makefile yet; PIP-52 will add it. Local run targets are `make backend` and `make frontend` (see README); they are not CI.

## Agent rules

1. Go tests: `-short` only.
2. Schema (new columns or tables, or changing how migrations work) needs Elliot's OK.
3. UI labelled "Needs Elliot's design" is built only to his spec. UI tickets describe behaviour only; do not redesign chrome.
4. Never edit `internal/bg` move generation, board, or XGID unless the ticket says so.
5. One PR per ticket. Branch `cursor/<ticket>-<slug>`.
6. Read the ticket's Exact files and Conflicts first. Edit only those files.
7. One open PR per hot file.
8. Grok models only. Do not write to Linear.

## Hot files (one agent at a time)

Copied from Linear on 2026-12-09. No GitHub PRs were open on these files then. One agent, one PR per file.

| File | Why | Collisions |
|------|-----|------------|
| `frontend/src/routes/+page.svelte` | Play/analyze/history shell | PIP-29 split first; then 47, 66, 69, 74, 75, 76, 84 |
| `backend/internal/game/session.go` | Live session store | PIP-52 gofmt; PIP-176 split; then 42→45→81→67; 153, 213 |
| `backend/internal/db/db.go` | SQLite open/migrate | Schema tickets (PIP-42, 81, 195) — Elliot OK |
| `backend/internal/db/quiz.go` | Quiz bank tables | PIP-139, PIP-51 |
| `backend/internal/api/quiz.go` | Quiz HTTP | PIP-51 |
| `backend/internal/api/server.go` | Route table | PIP-141, PIP-178 |
| `.github/workflows/ci.yml` | CI | PIP-52, then 128, 174 |
| `frontend/src/lib/components/Board.svelte` | Board UI | PIP-218 |
| `frontend/src/lib/components/HistoryPanel.svelte` | History UI | PIP-135, 209 |
| `backend/internal/bg/bot.go` | Bot play | Stay off unless the ticket says so |
| `frontend/src/routes/quiz/+page.svelte` | Quiz page | |
| `frontend/src/lib/api.ts` | HTTP client | PIP-134, 186 |
| `README.md` | Product docs | PIP-52 — this ticket does not edit it |

PIP-125 is this file only. Do not start other tickets in the same PR.
