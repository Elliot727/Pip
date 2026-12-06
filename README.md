# Pip

**A backgammon training tool.** SvelteKit frontend, Go backend.

Pip is a deliberate-practice tool for intermediate and advanced players who already know the rules and want to close the gap between "I know what I should do" and the decisions they actually make at the board. It is not an online multiplayer client or a social platform. It is focused on analysis, quizzes, and bot practice.

The name comes from the pip count, the race metric every serious player lives by.

## The core loop

1. See a position
2. Choose a move
3. Get instant equity feedback and a ranking
4. Play full games against bots at the strength you choose
5. Track your errors and patterns over time

## Features

**Analysis**
- Ranked checker plays with cubeless money equity, loss versus best, and win / gammon / backgammon probabilities
- Live move grading after every real human decision
- Grade bands: top, good, doubtful, error, blunder
- XGID paste and export so positions are shareable

**Quiz and drills**
- Ranked quiz drawn from a curated server-side position bank, with a persistent quiz rating
- Saved-game quiz from your own or the bots' past decisions
- Drill mode using a browser-local blunder bank scheduled with FSRS-4.5

**Bot practice**
- Full cubeless money games against a 14-rung bot ladder, from a random mover up to 3-ply search with Monte Carlo rollouts
- Seeded games for reproducible dice
- Bot-vs-bot spectator mode
- Resign, which is recorded as a rated loss

**History and improvement**
- Every game is stored as a compact binary log in SQLite
- Post-game review with an equity graph, grades, coach skill tags (hit, prime, race, bear off, anchor and so on), and a copyable XGID for any step
- Filter history by bot, result, date, and minimum grade
- Checker PR (average equity loss on your checker decisions, x1000)
- Glicko-2 ratings for you and every bot on the ladder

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

Narrow, standard, and wide are wider beams at the same depth, not different evaluations.

## Move grades

Based on equity loss for the side that moved. `GET /api/v1/config/grades` serves this table.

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
│  board UI, drill,    │                            │  rules, cubeless eval│
│  spectator, history  │                            │  0-4 ply, rollouts   │
│  blunder bank (local)│                            │  sessions, SQLite    │
└──────────────────────┘                            └──────────────────────┘
```

The frontend is deliberately thin. Rules, search, analysis, and bot play all live in Go, and the board only highlights destinations from the legal move list the server returns. The in-house engine in `backend/internal/bg` provides static evaluation, cubeless W/G/BG and money equity, 0 to 4 ply search, and Monte Carlo rollouts.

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

**Prerequisites:** Go, Node.js and npm.

```bash
# Install frontend dependencies
make install

# Terminal 1: build and run the Go API
make backend

# Terminal 2: run the frontend dev server
make frontend
```

The frontend is served at http://localhost:5173.

Game history and ratings are stored in SQLite at `~/.pip/pip.db`. Set `PIP_DB` to use a different path.

### Other make targets

| Target | What it does |
|--------|--------------|
| `make build` | Build the Go binary to `bin/pip` and the production frontend |
| `make build-server` | Build only the Go server |
| `make calibrate` | Full-strength Glicko-2 calibration across all ladder bots (150 games) |
| `make calibrate-quick` | Fast smoke run with light search and no rollouts |
| `make calibrate-full` | Heavy calibration sample (300 games) |
| `make test-long` | Long backend test suite (`PIP_LONG_TESTS=1`) |
| `make clean` | Remove `bin`, `frontend/build`, and `frontend/.svelte-kit` |

### Seeding the quiz bank

```bash
cd backend
go run ./cmd/seedquiz
```

This adds a reproducible starting bank (500 core and 500 advanced positions by default) from legal self-play positions scored by the same static evaluator used for grading. It is safe to re-run.

### Calibrating bot ratings

`backend/cmd/calibrate` plays bot-vs-bot money games and writes Glicko-2 ratings back to the same database. Bots start on ladder priors until calibrated.

## API

All routes are registered in `backend/internal/api/server.go`.

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/health` | Liveness |
| POST | `/api/v1/game/start` | Start a money game vs a ladder bot, with optional dice `seed` |
| GET | `/api/v1/game/{id}` | Current game state |
| POST | `/api/v1/game/{id}/move` | Human (White) move; server answers with the bot |
| POST | `/api/v1/game/{id}/resign` | Resign, recorded as a rated loss |
| POST | `/api/v1/game/xgid` | Start a session from an XGID |
| POST | `/api/v1/xgid/encode` | XGID for a live game |
| POST | `/api/v1/position/parse` | XGID to position and pip counts |
| POST | `/api/v1/position/encode` | Position to XGID |
| POST | `/api/v1/apply` | Apply one full turn to a position |
| POST | `/api/v1/moves` | Legal moves for a position |
| POST | `/api/v1/analyze` | Ranked moves, losses, and grades. Omitted `depth` is static; a ladder id ranks with that bot's search |
| GET | `/api/v1/history` | Saved games, filterable |
| GET | `/api/v1/history/{id}` | One game with its decoded move log |
| GET | `/api/v1/ratings` | Glicko-2 table plus head-to-head |
| GET | `/api/v1/ratings/human/history` | Human rating after each rated game |
| GET | `/api/v1/bots` | The ladder with ratings |
| GET | `/api/v1/config/grades` | Grade bands |
| GET | `/api/v1/trainer/opening` | Legal moves for a non-double opening roll (`d1`, `d2`) |
| GET | `/api/v1/quiz/next` | Next quiz position (`source=ranked`, `mine`, `bot`, or `mixed`) |
| POST | `/api/v1/quiz/answer` | Grade one played turn |
| GET | `/api/v1/quiz/rating` | Quiz rating and attempt history |
| POST | `/api/v1/spectate` | Bot-vs-bot game as playback frames |

## Current limits

- Cubeless money play only. There is no doubling cube and no match score
- No match play
- The human always plays White
- No user accounts. The blunder bank lives in the browser; game history and ratings live in the backend SQLite database

## Roadmap

- Doubling cube and cube decision trainer
- 7-point Crawford matches (opt-in), with Jacoby on and beavers off for live play. Imported money XGID rules bits are honored.
- Bot styles such as passive priming or pure race
- Match file import (`.mat` / XG) to extract quiz positions
- Theme packs such as holding games and backgames
- User accounts and cloud sync

## Non-goals

- Real-time multiplayer or live table play against other humans
- Tournament hosting or clocked human-vs-human matches
- Social features, chat, friends lists, or a human-vs-human ladder
- Replacing a full backgammon desktop suite such as GNU Backgammon

## Further reading

See [`IDEA.md`](./IDEA.md) for the full product vision, domain model, and design decisions.
