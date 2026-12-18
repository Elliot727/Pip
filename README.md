# Pip

> **DESKTOP OPTIMISED ONLY — NOT DESIGNED OR SUPPORTED FOR MOBILE.**
>
> Pip is built exclusively for desktop screens. Mobile phones and tablets are not supported, and the interface is not optimised for mobile use.

**A backgammon training tool.** SvelteKit frontend, Go backend.

Pip is a deliberate-practice tool for intermediate and advanced players who already know the rules and want to close the gap between "I know what I should do" and the decisions they actually make at the board. It is not an online multiplayer client or a social platform. It is focused on analysis, quizzes, and bot practice.

The name comes from the pip count, the race metric every serious player lives by.

## The core loop

1. See a position
2. Choose a move or cube action
3. Get instant equity feedback and a ranking
4. Play full games against bots at the strength you choose
5. Track your errors and patterns over time

## Features

**Analysis**
- Ranked checker plays with cubeless money equity, loss versus best, and win / gammon / backgammon probabilities. Analyze’s action row has a **Static** / ladder `.speed` select (same chrome as the dice). Omitted depth stays static; a ladder id ranks with that bot’s search
- Live move grading after every real human checker or cube decision. Checker plays use `ply1-plus` (`bg.GradeReference`) for every opponent, including Random. Saved games keep the grades they stored; they are not regraded. Grade bands do not change
- Grade bands: top, good, doubtful, error, blunder
- XGID paste and export so positions are shareable. Live **Copy** uses `POST /api/v1/xgid/encode` (cube and match), not the cubeless client string
- Analyze and quiz trays label **YOU** on the side to move and **BOT** on the other, without rotating the board

**Quiz and drills**
- Ranked quiz drawn from a curated server-side position bank, with a persistent quiz rating
- Ranked quiz pack picker (holding, backgame, prime, blitz, race, opening). Colour themes are not packs. Packs are empty until bank rows are tagged.
- Saved-game quiz from your own or the bots' past decisions, with an optional skill tag
- Drill mode using a browser-local blunder bank scheduled with FSRS-4.5, with a card list, tag filter, delete, and JSON backup
- `go run ./cmd/seedquiz` keeps contact and two-sided races; one-sided bear-offs are dropped as trivia
- `go run ./cmd/seedcube` fills the cube trainer bank (`double` and `take`); the same `-seed` is the same rows
- **Openings** in the more menu (`/openings`) drills the 15 non-double money-play rolls. The book lives in Go (`GET /api/v1/trainer/opening`)
- Cube trainer API: `GET /api/v1/quiz/next?kind=cube` then `POST /api/v1/quiz/answer` with `no-double` / `double` / `take` / `drop`. Next never returns the market. Beavers stay rejected

**Bot practice**
- Full games against a 14-rung bot ladder, from a random mover up to 3-ply search with Monte Carlo rollouts
- **Game type** in the chrome: **Money** (standalone game, no target score, cube on, gammons 2× / backgammons 3×) or **7-pt** (match to 7, score affects cube, Crawford). Each option’s tooltip and accessible description spell this out.
- **Double** and **Roll** ghost buttons when it is your turn to offer the cube or throw; the bot takes or drops a double immediately. The same grade bands as checker play score your double, take, drop, and no-double (rolling when you could have offered)
- Checkers move by click or drag; destinations still come from the server's legal list
- **Resign** is a ghost button next to **New game**. One click arms **Cancel** / **Single** / **Gammon** / **Backgammon** in that same row (no native dialog). Backgammon is disabled unless you still have a checker in the opponent's home or on the bar. A resign is a rated loss at cube × that level
- Result card: seed in the stats row, **Copy seed**, **Rematch (same dice)**. **Export result card** includes the seed. The XGID bar has a **Seed** field and **Play seed**. Seeds stay as decimal digits so int64 values are not rounded
- When the API is down, **New game** reads **Retry** (same on the loading overlay)
- Bot picker closed trigger shows rung number and bot name. Live Glicko as `1670 ±80` from `GET /api/v1/bots` (or ply labels until that answers) stays in the open dropdown
- **Bot style** next to the bot picker: **Std**, **Prime**, **Race**, or **Contact**. Same ladder bot, different eval mix. Not a board theme
- Theme picker caption: **Board colours, not bot personality.**
- Bot-vs-bot spectator mode, with optional dice `seed` and the same **Money** / **7-pt** length as live play. Bots double, take, or drop using the cube market. The spectator board shows the cube face and owner
- Chrome loads Inter from Google Fonts in `+layout.svelte`, so the declared stack is what you see

**History and improvement**
- Every game is stored as a compact binary log in PostgreSQL (gamelog v6 records cube grades on top of v5 cube/match events)
- Post-game review with an equity graph, grades (checker and cube), coach skill tags (hit, prime, race, bear off, anchor and so on), a copyable XGID for any step, and Play from here to start a live game from that replay position
- History Analytics blunder bank opens Drill on a missed position
- **Copy position**, **Copy moves**, and **Export all (.md)** print cube and match from v5 logs. Older v4 logs say Pip currently ignores cube fields instead of claiming there is no cube
- Filter history by bot, result, date, and minimum grade
- **Import match** in History: paste or load a GNU/Jellyfish `.mat` file or an XG text dump (XGID sequence). Plays are graded and stored unrated. Cube actions in `.mat` files are replayed and graded; a drop ends the imported game at the current stake. Beavers are rejected. Binary `.xg` is not parsed
- Checker PR (average equity loss on your checker decisions, x1000)
- Glicko-2 ratings for you and every bot on the ladder, updated once per money game or finished match
- Ratings → **You** plots **Your Glicko rating over time**. History rows are unique per game and match-game number, so a match can keep more than one point
- Idle ratings age RD on backend start (seven-day Glicko periods, RD capped at 350)
- Keyboard: Escape deselects, `u` / `z` undo a partial play, spectator arrows step replay. Ignored while typing in a field
- Replay chrome is named (**Previous turn**, **Pause replay** / **Play replay**, **Next turn**, **Exit spectator**). Result and ratings dialogs trap focus; board points have labels
- Vitest coverage includes BotPicker, StylePicker, ThemePicker, PackPicker, and EquityGraph plus the API, keyboard, and a11y helpers

## Bot ladder

Defined in `backend/internal/bg/bot_levels.go`, weakest to strongest. If you don't pick a difficulty, `ply2-full` is used.

| # | Id | Description |
|---|----|-------------|
| 1 | `random` | A legal move at random |
| 2 | `basic` | 0-ply, pips and blots |
| 3 | `aggressive` | 0-ply, prefers hitting |
| 4 | `ply1-narrow` | 1-ply over a short list |
| 5 | `ply1-full` | 1-ply over every move, basic eval |
| 6 | `ply1-plus` | 1-ply with the full eval |
| 7 | `ply2-narrow` | 2-ply, narrow beam |
| 8 | `ply2-full` | 2-ply standard (default) |
| 9 | `ply2-wide` | 2-ply, wide beam |
| 10 | `rollout` | 2-ply shortlist, then Monte Carlo |
| 11 | `ply3-narrow` | 3-ply, narrow beam |
| 12 | `ply3-full` | 3-ply standard |
| 13 | `ply4-narrow` | 4-ply, last leaf is static |
| 14 | `ply3-rollout` | 3-ply shortlist, then Monte Carlo |

Narrow, standard, and wide are wider beams at the same depth, not different evaluations. Optional `style` (`prime`, `race`, `contact`) remixes the leaf eval on those same ids.

## Move grades

Based on equity loss for the side that moved. Cube actions use the same bands: loss is the mover's market equity versus the best of no-double, double, take, or drop (money equity, or match-winning chance). `GET /api/v1/config/grades` serves this table.

| Class | Equity loss |
|-------|-------------|
| Top | < 0.01 |
| Good | < 0.02 |
| Doubtful | < 0.04 |
| Error | < 0.08 |
| Blunder | otherwise |

Doubtful or worse goes into the blunder bank.

## Architecture

```
┌──────────────────────┐        HTTP / JSON         ┌──────────────────────┐
│  SvelteKit frontend  │ ←────────────────────────→ │  Go API (backend)    │
│  board, openings,    │                            │  rules, cube, match  │
│  spectator, history  │                            │  cubeless eval       │
│  blunder bank (local)│                            │  0-4 ply, PostgreSQL │
└──────────────────────┘                            └──────────────────────┘
```

The frontend is deliberately thin. Rules, search, analysis, bot play, the opening book, and ratings all live in Go. The board only highlights destinations from the legal move list the server returns. The in-house engine in `backend/internal/bg` provides static evaluation, cubeless W/G/BG and money equity, 0 to 4 ply search, and Monte Carlo rollouts. When both sides are in the home board with no contact, cubeless W uses a one-sided bear-off database (54,264 positions, built once at first use); other races stay on the EPC CDF, and gammons stay on the first-off EPC estimate. Production is a static SvelteKit build plus the Go binary behind Caddy on one origin.

```
Pip/
├── backend/     # Go module (github.com/Elliot727/pip-backend)
├── frontend/    # SvelteKit app
├── deploy/
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── go.work
```

## Getting started

**Prerequisites:** Go, Node.js and npm, and PostgreSQL (Docker Compose or a local 16+ server).

```bash
# Start PostgreSQL (named volume pip-pg)
docker compose up -d postgres

# Install frontend dependencies
make install

# Terminal 1: build and run the Go API
export DATABASE_URL=postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable
make backend

# Terminal 2: run the frontend dev server
make frontend
```

The frontend is served at http://localhost:5173. Vite proxies `/api` and `/health` to the Go process on `:8080`. Leave `VITE_API_URL` unset in development.

Game history and ratings are stored in PostgreSQL. Set `DATABASE_URL` (required). `go test -short ./...` uses the same URL, or `postgres://pip:pip@127.0.0.1:5432/pip?sslmode=disable` when unset, and clones a disposable database per test. Run a backup before deploying any schema-change PR. `make fixture` seeds the database in `DATABASE_URL`.

To copy an existing SQLite `~/.pip/pip.db` into PostgreSQL (PIP_DB still locates that file for this tool only):

```bash
cd backend
go run ./cmd/importpg -dry-run
go run ./cmd/importpg
```

`importpg` opens SQLite read-only, writes a timestamped `VACUUM INTO` copy under `~/.pip/backups/`, copies every table (games and binary gamelogs, quiz, ratings, history), advances identity sequences past imported ids, and prints a pass/fail verification report. Re-running is a no-op unless the target already holds different rows (`-force` overwrites).

Heavy work (deep analyze, spectate, imports) is capped by `PIP_MAX_HEAVY` (default `max(1, NumCPU/2)`). When the cap is full the API waits 250ms, then returns `503 {"error":"server busy, try again"}` with `Retry-After: 2`. Live game routes and static analyze are not limited. Checker `/analyze` ranks use an in-memory LRU sized by `PIP_ANALYZE_CACHE` (default 256; `0` disables). Only completed results are stored. Responses include `X-Pip-Cache: hit|miss`. Cube mode is not cached. Rollout and ply3-rollout ranks are cached because `RankedSearchMoves` skips Monte Carlo.

```bash
# Same local checks as CI (gofmt, go vet, go test -short, svelte-check, vitest)
make check

# Frontend tests only
cd frontend && npm test

# Backend tests (always -short; full `go test ./...` is ~10 minutes)
cd backend && go test -short ./...
```

Same-origin Docker (UI and API on http://localhost:8080, PostgreSQL in the `pip-pg` volume):

```bash
docker compose up --build
curl -fsS localhost:8080/health
```

Compose publishes **loopback only** (`127.0.0.1:8080` → container `:8000`, `127.0.0.1:5432` → Postgres). To expose the UI on a LAN, change the ports mapping to `"8080:8000"`. Do not set `VITE_API_URL` for that recipe. Details are in `frontend/README.md`.

The image runs as user `pip` (non-root) with a read-only root filesystem. Caddy listens on unprivileged `:8000`. The API reads `DATABASE_URL` (`postgres://pip:pip@postgres:5432/pip?sslmode=disable` in Compose).

### Before you open a PR

Run `make precheck` (`scripts/precheck.sh`). It checks only what changed: `gofmt -l`, `go vet`, and `go test -short` for touched Go packages and the packages that import them; vitest `related` plus `npm run check` for frontend edits. Docs-only changes skip those suites. It never runs Go tests without `-short`. Use `--base REF` to pick the merge base. An opt-in pre-push hook is documented in the script header. `PRECHECK_FULL=1` runs `make check`.

Dependabot opens weekly grouped minor/patch PRs for Go (`backend/`), npm (`frontend/`), and GitHub Actions; the swarm reviews them like any other PR.

### Other make targets

| Target | What it does |
|--------|--------------|
| `make build` | Build the Go binary to `bin/pip` and the production frontend |
| `make build-server` | Build only the Go server |
| `make test` | `go test -short ./...` then frontend `npm test` |
| `make fmt` | `gofmt -w backend` |
| `make vet` | `go vet ./...` in backend |
| `make check` | gofmt check, `go vet`, `go test -short`, `npm run check`, `npm test` |
| `make precheck` | Check only the files you changed (`gofmt`, `go vet`, `go test -short`, vitest related) |
| `make calibrate` | Full-strength Glicko-2 calibration across all ladder bots (150 cubeless money games). Add `-cube` or `-match 7` on `./bin/calibrate` for cubeful money or Crawford matches |
| `make calibrate-quick` | Fast smoke run with light search and no rollouts |
| `make calibrate-full` | Heavy calibration sample (300 games) |
| `make test-long` | Long backend test suite (`PIP_LONG_TESTS=1`) |
| `make slowtests` | Print `-short` tests slower than 500ms (`scripts/slowtests.py`) |
| `make caddy-check` | `caddy validate` in the `caddy:2-alpine` image (skips if Docker is missing) |
| `make fixture` | Seed `DATABASE_URL` with deterministic games, quiz, and cube rows |
| `make backup` | Timestamped SQL dump of PostgreSQL |
| `make clean` | Remove `bin`, `frontend/build`, and `frontend/.svelte-kit` |

### Backing up the database

`make backup` runs `go run ./cmd/backup`. It writes a timestamped SQL dump of every user-data table (including binary gamelogs) and keeps the newest `-keep` Pip backup files (default 10). Files are `~/.pip/backups/pip-YYYYMMDD-HHMMSS.sql`. `DATABASE_URL` (or `-url`) selects the database.

```bash
make backup
# same as:
cd backend && go run ./cmd/backup [-url DATABASE_URL] [-out dir] [-keep 10]
```

Restore truncates user-data tables and replays the dump. Refuse a file that is not a Pip PostgreSQL backup.

```bash
cd backend && go run ./cmd/backup -restore ~/.pip/backups/pip-YYYYMMDD-HHMMSS.sql [-url DATABASE_URL]
```

### Seeding the quiz bank

```bash
cd backend
go run ./cmd/seedquiz
```

This adds a reproducible starting bank (500 core and 500 advanced positions by default) from legal self-play positions scored by the same static evaluator used for grading. Only contact and two-sided races are kept. It is safe to re-run. Those rows are stored with `source=seedquiz`.

`-classify` tags new `source=seedquiz` rows with a game-plan family (`holding`, `backgame`, `prime`, `blitz`, `race`, `opening`) when the classifier is sure. `-classify-existing` retags rows where `family` is empty and `source` is `seedquiz`. Neither overwrites a non-empty family. Either flag prints a family histogram at the end.

Researched positions are JSONL (`xgid`, `dice`, `family`, `source`, optional `best` / `tier`):

```bash
cd backend
go run ./cmd/importquiz positions.jsonl
```

Illegal XGIDs are rejected. A duplicate xgid+dice with an empty family is skipped. A duplicate with a theme family (`holding`, `backgame`, `prime`, `blitz`, `race`, `opening`) updates family and tier so import can tag a seedquiz row. `GET /api/v1/quiz/next?source=ranked&family=holding` returns 204 when that pack is empty. Imported `source` is stored so seedquiz rows can be deactivated later.

`go run ./cmd/exportquiz` dumps that ranked bank as the same JSONL (`xgid`, `dice` as `[d1,d2]`, `family`, `source`, `tier`), ordered by id. Default is stdout; `-out file.jsonl` writes a file. Filters: `-family`, `-tier`, `-source`. Inactive rows are skipped unless `-include-inactive`. Summary counts go to stderr.

The cube trainer bank (`quiz_cube_position`) is a separate command. Same `-url` default (`DATABASE_URL`). `-seed` is deterministic (default `20261114`). `-double N` and `-take N` default to 200 each. Optional `-in file.jsonl` of `{"xgid","prompt"}` researched positions. Every stored XGID is pre-roll (dice `00`). Duplicate `(xgid, prompt)` is ignored, so reruns add nothing. After seeding, `GET /api/v1/quiz/next?kind=cube` returns a position instead of 204.

```bash
cd backend
go run ./cmd/seedcube
# same as:
go run ./cmd/seedcube -seed 20261114 -double 200 -take 200
go run ./cmd/seedcube -in cube-positions.jsonl
```

### Calibrating bot ratings

`backend/cmd/calibrate` plays bot-vs-bot games and writes Glicko-2 ratings back to the same database. Default is cubeless money so published priors stay meaningful. `-cube` is cubeful money (Jacoby on, beavers off). `-match 7` is a 7-point Crawford match. A fresh database seeds bots from `backend/internal/rating/ladder_calibrated.json` (existing rows are left alone). `-reset` reseeds to those priors.

To regenerate the shipped file after a cubeless-money calibrate (do not run this in CI; it is slow):

```bash
cd backend
go run ./cmd/calibrate -reset -n 150 -write-priors ./internal/rating/ladder_calibrated.json
# export an already-calibrated DB without playing:
go run ./cmd/calibrate -write-priors ./internal/rating/ladder_calibrated.json
```

### Benchmarking bots

`backend/cmd/botbench` plays mirrored bot-vs-bot games and reports points per game for A, a standard error, and a 95% CI. It does not write the database or Glicko ratings (`calibrate` does that).

Each `-games` seed is played twice with sides swapped and the same dice stream so luck cancels. `-j` (default all CPUs) must not change ppg / se / CI / win% / gammon% for a given `-seed`. Cubeless money counts gammons; `-cube` is Jacoby money; `-match 7` is a 7-point Crawford match (cube implied). `-style-a` / `-style-b` are `prime`, `race`, or `contact`.

```bash
cd backend
go run ./cmd/botbench -a ply2-full -b ply1-plus -games 1000 -seed 1
go run ./cmd/botbench -a random -b ply2-full -games 200 -seed 1 -json
go run ./cmd/botbench -a ply2-full -b ply1-plus -games 200 -seed 1 -style-a prime -match 0
```

JSON: `{"a","b","games","ppg","se","ci95","winPct","gammonPct","msPerMove":{"a","b"}}`.

### Dumping a stored game log

`cmd/logdump` prints a saved PIP1 blob as text. It opens PostgreSQL through `DATABASE_URL` (or `-url`).

```bash
cd backend
go run ./cmd/logdump -list
go run ./cmd/logdump -id <gameID>
go run ./cmd/logdump -id <gameID> -json
go run ./cmd/logdump -raw game.pip1
```

`-url` defaults to `DATABASE_URL`. Text output is the game row (status, bot, source, result, winner), then the header (version, first side, bot level, open dice, analysis, match length, scores, and human colour from byte 14), then one line per event (kind, side, dice, plays, equity, loss, luck, cube action). `-json` prints the same decoded detail as `GET /api/v1/history/{id}`. Exit 1 on an unknown id or a corrupt blob.

## Security model

Pip has no authentication. Anyone who can reach the API can read history and ratings, start games, and import matches. Safety is bind address plus CORS:

- The Go process listens on `PIP_BIND:PORT` (defaults `127.0.0.1:8080`). Only this machine can connect. Set `PIP_BIND=0.0.0.0` to listen on every interface (for example a phone on the LAN).
- CORS allows `http://localhost:5173` and `http://127.0.0.1:5173` (the Vite dev server). `PIP_CORS_ORIGIN` overrides; comma-separated lists are allowed. `*` only when you set it explicitly. A matching `Origin` is echoed and responses include `Vary: Origin`.
- `docker compose` publishes `127.0.0.1:8080:8000`. The Go process inside the image still binds loopback; Caddy reverse-proxies to it. To reach the UI from another machine, change the compose ports to `"8080:8000"` and set a matching `PIP_CORS_ORIGIN` if the browser talks to the API cross-origin.

There is no TLS. Production is same-origin behind Caddy on one host.

## API

All routes are registered in `backend/internal/api/server.go`.

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/health` | Liveness |
| POST | `/api/auth/signup` | Create an account `{ handle, password, email? }`; sets HTTP-only `pip_session` |
| POST | `/api/auth/signin` | Sign in `{ handle, password }`; sets HTTP-only `pip_session` |
| POST | `/api/auth/signout` | Invalidate the session cookie |
| GET | `/api/auth/me` | Current signed-in account, or 401 |
| POST | `/api/auth/import-local` | Attach this database's pre-account local games, rating history, and quiz attempts to the signed-in account (idempotent; does not change online rating) |
| GET | `/api/profiles/me` | Signed-in public profile fields (401 if unsigned) |
| PATCH | `/api/profiles/me` | Update `{ handle?, country?, avatarId? }`; handle cooldown 14 days |
| GET | `/api/profiles/{handle}` | Public profile by handle (404 unknown); no email/password/session |
| POST | `/api/v1/game/start` | Start a game vs a ladder bot. Optional dice `seed` (JSON number, int64 digits), `matchLength` (7 for Crawford), `humanColor`, and `style` (`prime`, `race`, `contact`) |
| GET | `/api/v1/game/{id}` | Current game state |
| POST | `/api/v1/game/{id}/move` | Human move; server answers with the bot |
| POST | `/api/v1/game/{id}/double` | Offer the cube before rolling; the bot takes or drops |
| POST | `/api/v1/game/{id}/roll` | Roll after a cube decision |
| POST | `/api/v1/game/{id}/take` | Take a bot double |
| POST | `/api/v1/game/{id}/drop` | Drop a bot double |
| POST | `/api/v1/game/{id}/resign` | Resign `{level: 1, 2, or 3}` (single, gammon, backgammon); omitted level is a single. Recorded as a rated loss |
| POST | `/api/v1/game/xgid` | Start a session from an XGID; optional `humanColor` and `style` |
| POST | `/api/v1/xgid/encode` | XGID for a live game |
| POST | `/api/v1/position/parse` | XGID to position and pip counts |
| POST | `/api/v1/position/encode` | Position to XGID |
| POST | `/api/v1/apply` | Apply one full turn to a position |
| POST | `/api/v1/moves` | Legal moves for a position |
| POST | `/api/v1/analyze` | Ranked moves, losses, and grades. Omitted `depth` is static; a ladder id ranks with that bot's search |
| GET | `/api/v1/history` | Saved games, filterable |
| GET | `/api/v1/history/details` | Same filters as `/history`, with decoded move logs (paged; default 100) |
| GET | `/api/v1/history/{id}` | One game with its decoded move log |
| POST | `/api/v1/import/xg` | Import an XGID sequence / XG text dump into unrated history |
| POST | `/api/v1/import/mat` | Import Jellyfish/GNU `.mat` text into unrated history (`source: import`) |
| GET | `/api/v1/ratings` | Glicko-2 table plus head-to-head |
| GET | `/api/v1/ratings/human/history` | Human rating after each rated game (`gameId` + `gameNumber`) |
| GET | `/api/v1/bots` | The ladder with ratings |
| GET | `/api/v1/config/grades` | Grade bands |
| GET | `/api/v1/trainer/opening` | Money-play opening book: `index=0…14`, or `d1` and `d2` |
| GET | `/api/v1/quiz/next` | Next quiz position (`source=ranked`, `mine`, `bot`, or `mixed`; ranked may take `tier` core or advanced and `family` holding, backgame, prime, blitz, race, or opening; saved games may take `tag`; `kind=cube` or `mode=cube` for the cube trainer) |
| POST | `/api/v1/quiz/answer` | Grade one played turn, or a cube action (`no-double`, `double`, `take`, `drop`) |
| GET | `/api/v1/quiz/rating` | Quiz rating and attempt history |
| POST | `/api/v1/spectate` | Bot-vs-bot playback frames. Optional dice `seed` and `matchLength` (0 or 1–25, the MET table; 7 for Crawford). Frames include `cubeValue` / `cubeOwner` |

### HTTP contract snapshot

Every `Handler()` route in `backend/internal/api/server.go` is snapshotted (method, path, status, sorted JSON keys) into `backend/internal/api/testdata/api_contract.json`, and must also appear in the table above. Compare with:

```bash
cd backend && go test -short ./internal/api/ -run Contract
```

Intended shape changes rewrite the golden in the same PR:

```bash
cd backend && go test -short ./internal/api/ -run Contract -update
```

## Current limits

- Live **Double** / **Roll** are shipped; there is no take/drop chrome when the bot offers the cube. The cube trainer API is `GET /quiz/next?kind=cube` plus `POST /quiz/answer` with `action`; beavers stay rejected
- Checker search is still cubeless; the cube on the board is the live stake, not a cubeful search
- Live play is Jacoby on, beavers off. Imported money XGID rules bits are honored
- `.mat` cube actions (Doubles / Takes / Drops) are replayed and graded; a drop ends the imported game at the current stake. Beavers are rejected
- No user accounts. The blunder bank lives in the browser; game history and ratings live in PostgreSQL

## Roadmap

- Take/drop chrome for a bot double, and the cube decision trainer UI
- Cubeful checker search
- Tagging the ranked quiz bank with researched holding / backgame / prime positions
- Theme packs such as holding games and backgames
- User accounts and cloud sync

## Non-goals

- Real-time multiplayer or live table play against other humans
- Tournament hosting or clocked human-vs-human matches
- Social features, chat, friends lists, or a human-vs-human ladder
- Replacing a full backgammon desktop suite such as GNU Backgammon

## Further reading

See [`IDEA.md`](./IDEA.md) for the full product vision, domain model, and design decisions.

See [`docs/GLOSSARY.md`](./docs/GLOSSARY.md) for domain terms and the code that owns each number.
