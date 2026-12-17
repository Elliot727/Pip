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
- `game` — live sessions (`session.go`, `start.go`, `human.go`, `bot_turn.go`, `finish.go`, `state.go`), match/cube, `.mat`/XG import, gamelog events
- `gamelog` — versioned binary log (PIP1; v5 cube/match, v6 cube grades)
- `api` — HTTP handlers; every route is registered in `server.go`
- `db` — SQLite: games, ratings, quiz bank and history
- `rating` — Glicko-2 for humans, bots, and quiz
- `mat` — Jellyfish/GNU `.mat` parser
- `quizindex` — history decisions → quiz / blunder-bank positions
- `testutil` — shared test helpers (`OpenDB`, `NewServer`, `Do`, `MustBoard`, `StartBoard`, `WithDice`, `FixedClock`); import only from `package foo_test` (cycle rule)

## backend/cmd

- `.` (`main.go`) — HTTP server on `:8080` (`PORT` overrides)
- `calibrate` — bot-vs-bot Glicko calibration
- `seedquiz` — generate ranked quiz bank from self-play
- `importquiz` — import JSONL quiz positions
- `fixturedb` — deterministic SQLite fixture (`make fixture`; then `PIP_DB=./fixture.db make backend`)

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

Never `go test ./...` without `-short` (full suite ~10 minutes). Never `make test-long`. `make check` is not in the Makefile yet; PIP-52 will add it. Local run targets are `make backend` and `make frontend` (see README); they are not CI. `make fixture` writes `./fixture.db`; then `PIP_DB=./fixture.db make backend`.

## Agent rules

1. Go tests: `-short` only.
2. Schema (new columns or tables, or changing how migrations work) needs Elliot's OK.
3. UI labelled "Needs Elliot's design" is built only to his spec. UI tickets describe behaviour only; do not redesign chrome.
4. Never edit `internal/bg` move generation, board, or XGID unless the ticket says so.
5. One PR per ticket. Branch `cursor/<ticket>-<slug>`.
6. Read the ticket's Exact files and Conflicts first. Edit only those files.
7. One open PR per hot file.
8. Grok models only. Do not write to Linear.

## Review format

Cloud agents cannot POST GitHub pull-request reviews (`POST /repos/{owner}/{repo}/pulls/{number}/reviews` returns **403**). The reviewer is the same identity that opened the PR (`cursor[bot]`); GitHub also rejects self-approval. Do not change GitHub token or app scopes to work around this (account-level).

Post **one issue comment** instead of a GitHub review event. First line is the verdict; include the head SHA on its own line:

```
GROK REVIEW: APPROVE
SHA: <head sha>
```

or

```
GROK REVIEW: CHANGES_REQUESTED
SHA: <head sha>
```

`REVIEW: APPROVE` and `REVIEW: CHANGES_REQUESTED` are also accepted (`SHA:` still required). `GROK REVIEW: REQUEST CHANGES` matches existing swarm comments. SHA is the PR head (7+ hex chars). The coordinator merges only on **APPROVE** whose SHA equals the current PR head. Re-review after new commits.

## Merge policy

A PR may merge only when all three hold. Check them from the GitHub PR page or `gh pr view` / `gh pr checks` — no extra tools. Do not set GitHub branch protection here (PIP-128). Do not edit `ci.yml` (PIP-52).

1. **Reviewed.** Newest issue comment is `GROK REVIEW: APPROVE` or `REVIEW: APPROVE` whose `SHA:` equals the current PR head (PIP-126 grammar). Any push after that comment voids the approval; re-review.
2. **CI green on that head.** Jobs named `backend` and `frontend` (`.github/workflows/ci.yml`) succeeded on that SHA.
3. **On latest main.** Head contains current `origin/main` (rebased or merged). `backend` and `frontend` re-ran green after that. If main moved, rebase and wait for those jobs again.

**Push voids approval.** A new commit changes the head SHA; the previous APPROVE no longer matches.

**Main red = stop merging.** If `backend` or `frontend` failed on `main`, merge nothing except one fix-forward PR that restores those jobs.

Serialise merges that touch the same hot file. Merge at most one PR per `main` CI cycle: wait for `main`'s `backend` and `frontend` to finish green before the next merge.

### Coordinator checklist (before each merge)

- Newest comment is APPROVE; `SHA:` equals `gh pr view N --json headRefOid` (or the SHA on the PR page).
- `gh pr checks N` (or the Checks tab): `backend` and `frontend` success on that SHA.
- Branch is up to date with `main` (`gh pr view N --json mergeStateStatus` is not `BEHIND`; or the PR page says up to date). If it was behind, rebase/merge `main` and re-check the two bullets above.
- `main` itself is green (`backend` + `frontend` on the default branch). If red, stop.
- No other open PR already merging the same hot file.
- PR body has the seven PIP-193 headings filled (see **PR body**).

## PR body

`.github/pull_request_template.md` (PIP-193). Stable `##` headings, each once, in this order: Ticket, What changed, Files touched, Schema change, Tests, UI, Blocked by / conflicts. Check a body file with `scripts/check-pr-body.sh <file>` (good/bad samples in `scripts/testdata/`). Changing a heading must update the checker. Review grammar and the merge gate stay in the sections above.

## Hot files (one agent at a time)

Copied from Linear on 2026-12-09. No GitHub PRs were open on these files then. One agent, one PR per file.

| File | Why | Collisions |
|------|-----|------------|
| `frontend/src/routes/+page.svelte` | Play/analyze/history shell | PIP-29 split first; then 47, 66, 69, 74, 75, 76, 84 |
| `backend/internal/game/session.go` (+ `start.go`, `human.go`, `bot_turn.go`, `finish.go`, `state.go`) | Live session store (PIP-176 split) | then 42→45→81→67; 153, 213 |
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

PIP-125 created this file. PIP-126 added Review format. PIP-127 added Merge policy. PIP-193 documents the PR template headings. Do not start other AGENTS.md tickets in the same PR.

## Recipes

Checked against `main` on 2026-12-09. Each recipe names the files and the test to add.

### API route

1. Register in `backend/internal/api/server.go` `Handler()` (from line 29).
2. Implement the handler under `backend/internal/api/` (new file or next to the feature).
3. Add a row to the README API table (`README.md` from line 204).
4. Add a helper in `frontend/src/lib/api.ts` and a vitest in `frontend/src/lib/api.test.ts`.
5. Add a Go test under `backend/internal/api/` (`go test -short`).

### Trainer page

1. New route folder, same shape as `frontend/src/routes/cube/+page.svelte` or `frontend/src/routes/openings/+page.svelte` (static SPA; see `frontend/src/routes/+layout.ts`).
2. Pure logic in `frontend/src/lib/` with a sibling `*.test.ts` (see `frontend/src/lib/cubeQuiz.ts` / `frontend/src/lib/openings.ts`).
3. Until PIP-143 (training hub), add a more-menu link in `frontend/src/routes/+page.svelte` (line 1955). Then register on the hub instead.
4. If it needs a new endpoint, follow **API route**.

### localStorage key

- Name `pip-<thing>-v1` (read/write in `try/catch`; see `frontend/src/routes/+page.svelte` 433–443 and `frontend/src/lib/packs.ts` 16–37).
- Test parse/default in that module’s vitest (`frontend/src/lib/packs.test.ts`).

### DB column or table

Needs Elliot’s OK first. Back up `~/.pip/pip.db` (copy the file until PIP-180).

1. Follow `ensureGameSourceColumn` in `backend/internal/db/db.go` (line 134). Quiz tables use the same pattern in `backend/internal/db/quiz.go`.
2. Call it from `migrate()` / `migrateQuiz()`.
3. Test in `backend/internal/db/quiz_migrate_test.go` (`go test -short`). Do not change how migrations work (PIP-195).

### Gamelog bump

1. Add the next `VersionV*` in `backend/internal/gamelog/format.go`. Keep `Decode` for v1–v6 (`knownVersion` at line 182).
2. Header is 16 bytes. Bytes 10–13 are analysis, matchLen, scoreW, scoreB (`Decode` at 548–556). Bytes 14–15 stay unused.
3. Round-trip old versions in `backend/internal/gamelog/format_test.go`.

## Known traps

1. `go test ./...` is ~10 minutes. Only `go test -short ./...` is allowed (`.github/workflows/ci.yml` 34–38).
2. `Session.Human` is `json:"-"` (`backend/internal/game/session.go` 39). Analytics, blunder bank, coach, and History count `ev.side === 1` as the human (`frontend/src/lib/analytics.ts` 60, `frontend/src/lib/blunderBank.ts` 83, `frontend/src/lib/coach.ts` 98–99, `frontend/src/lib/components/HistoryPanel.svelte` 179). PIP-131.
3. `.mat` and XG imports grade White only (`backend/internal/game/importmat.go` 142, `backend/internal/game/importxg.go` 136). Cube actions in `.mat` are skipped (`backend/internal/game/importmat.go` 20–21). PIP-130, PIP-136.
4. Gamelog is binary v1–v6 with a 16-byte header (`backend/internal/gamelog/format.go` 1–13 and 534–556). Old versions must still decode.
5. Schema is ad-hoc `ensure*Column` in `backend/internal/db/db.go` (122–140) and `backend/internal/db/quiz.go`. Any schema change needs Elliot’s OK.
6. `frontend/src/routes/+page.svelte` is 3360 lines (PIP-29 will split it). Live session code is split across `session.go`, `start.go`, `human.go`, `bot_turn.go`, `finish.go`, and `state.go` (PIP-176); one PR at a time on those files.

## Where design decisions live

UI tickets describe behaviour only. Elliot designs chrome. Anything labelled Needs Elliot's design is built only to his spec. Do not restyle, rename classes, or invent layout.
