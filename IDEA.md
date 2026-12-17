# Pip

**Backgammon training tool**  
SvelteKit frontend + Go backend

---

## 1. Vision

Deliberate practice tool for backgammon.

Core loop:

1. See a position
2. Choose a move or cube action
3. Get immediate equity feedback and ranking
4. Practice full games against bots at chosen strength
5. Track errors and patterns over time

Not an online multiplayer client. Not a social platform. Focused only on improvement: analysis, quizzes, and bot practice.

**Who it's for:** intermediate and advanced players who already know the rules and want to close the gap between “I know what I should do” and actual over-the-board decisions. Beginners can use setup and analysis, but the product is not a rules tutorial.

**What success looks like:** after a session you can point at the moves you misplayed, by how much equity you lost, see patterns (e.g. “I overstack when the race is close”), and play full games against bots that match the skill level you want to stress.

---

## 2. Product principles

| Principle | Meaning |
|-----------|---------|
| Instant feedback | Every decision has a grade; no waiting for a full match to learn |
| Position-first | The board is the UI; chat, social, and clocks are out of scope for live multiplayer |
| Honest difficulty | Equity and rankings come from real analysis, not simplified heuristics only |
| Practice, not ladder | Bots exist to train; you are rated against them. No human-vs-human ladder or matchmaking |
| Thin frontend | UI in SvelteKit; rules, search, analysis, and bot play live in Go |

---

## 3. Features

### Board and positions

- **Interactive board** — click-to-move and drag, checkers, bar, home, and the cube face (value and owner)
- **Position setup + XGID paste** — load/export standard IDs so positions are shareable. Cube, score, and match fields are kept; live Copy uses `POST /api/v1/xgid/encode`
- **Legal move generation and highlighting** — the server returns the legal moves; the board only highlights destinations from that list

### Analysis and quiz

- **Position analysis** — ranked checker plays with leaf equity, loss vs best, and cubeless win/gammon/backgammon probs. Money at cube 1 is cubeless. Matches and turned-cube money use cubeful leaf eval (Janowski + MET). Live games and `POST /api/v1/analyze` with omitted `depth` use that static ranking (`RankedStaticMoves`). When `depth` is a ladder id, `/analyze` ranks with that bot's search (`RankedSearchMoves`); GradeBands stay the same. An unknown id is 400. The handler deadline is 5s. Analyze chrome sends that id from a `.speed` select (Static omits `depth`)
- **Live move grade** — after a human checker decision with a real choice, or a cube action (double, take, drop, or rolling when they could have doubled), the session carries a grade (`lastGrade`). Checker plays are ranked by `ply1-plus` (`GradeReference`) for every opponent, including Random; older saved games keep the grades they stored
- **Ranked quiz** — `GET /api/v1/quiz/next?source=ranked` returns a random curated `{id, xgid, dice}` from the server-side `quiz_position` bank. Optional `tier` (`core`|`advanced`) and `family` (`holding`|`backgame`|`prime`|`blitz`|`race`|`opening`) keep only matching rows. An unknown value is 400. Empty filters include untagged seedquiz rows. `POST /api/v1/quiz/answer` grades one full turn (rank, loss, grade, best notation). The persistent quiz rating and attempt log change only when that answer is an active bank row (the position id, or the same xgid and dice). Any other position is graded and left unrated. The response never includes the answer; no matching row is 204
- **Saved-game quiz** — `source=mine`, `source=bot`, and `source=mixed` on the same route still return a saved decision from history. They do not use the ranked bank. Optional `tag` keeps a decision whose coach label matches (`HIT`, `PRIME`, and the rest). The quiz chrome selects map onto these query params
- **Drill mistakes** — the on-board trainer uses only the browser-local blunder bank and FSRS schedule. It is personal practice and never changes the ranked quiz rating
- **Quiz bank seeding** — `go run ./cmd/seedquiz` adds a reproducible initial bank (500 core and 500 advanced by default) from legal self-play positions scored by the same static evaluator used for grading. Only White-to-move positions are stored. Self-play rows leave `family` empty. Re-running is safe. Researched theme packs load with `go run ./cmd/importquiz file.jsonl` (`xgid`, `dice`, `family`, `source`; optional `best`, `tier`). A duplicate xgid+dice with a family tags the existing row. `source` is stored so seedquiz rows can be deactivated later
- **Blunder classification** — top / good / doubtful / error / blunder (thresholds in §5, served by `GET /api/v1/config/grades`)
- **Cube analysis** — Analyze has a Checkers / Cube toggle. Cube mode posts `mode=cube` and shows No double / Take / Pass. Beavers stay off.
- **Cube decision trainer** — `/cube` and `GET /api/v1/quiz/next?kind=cube` (also `mode=cube`) return a pre-roll `{id, xgid, kind, prompt}` from `quiz_cube_position` and never include the market. `POST /api/v1/quiz/answer` with `action` (`no-double`, `double`, `take`, `drop`) returns rank, loss, grade, and best. Beavers are rejected. Empty bank is 204.

### Bot practice

- **Play full games against bots** — money at cube 1 is cubeless. In a match, or once the money cube is turned, 1-ply and deeper bots search with cubeful leaves (Janowski + MET). Cube *actions* (double/take/drop) are a separate path. The human sits as White by default, or Black via `humanColor`. Opening is one die each; higher plays both, then every turn is a fresh roll
- **Strength levels** — the 14-rung ladder in `backend/internal/bg/bot_levels.go`, weakest to strongest. Omitted difficulty is `ply2-full`. Legacy aliases (`easy`, `medium`, `hard`, `expert`) still parse

  1. Random (`random`) — a legal move at random
  2. 0-Ply Basic (`basic`) — 0-ply basic eval (pips and blots)
  3. 0-Ply Aggressive (`aggressive`) — 0-ply eval that prefers hitting
  4. 1-Ply Narrow (`ply1-narrow`) — 1-ply over a short list
  5. 1-Ply Full (`ply1-full`) — 1-ply over every move, basic eval
  6. 1-Ply + Eval (`ply1-plus`) — 1-ply with the full eval
  7. 2-Ply Narrow (`ply2-narrow`)
  8. 2-Ply Standard (`ply2-full`) — default
  9. 2-Ply Wide (`ply2-wide`)
  10. 2-Ply + Rollout (`rollout`) — 2-ply shortlist, then Monte Carlo
  11. 3-Ply Narrow (`ply3-narrow`)
  12. 3-Ply Standard (`ply3-full`)
  13. 4-Ply Narrow (`ply4-narrow`) — one more reply; the last leaf is static
  14. 3-Ply + Rollout (`ply3-rollout`) — 3-ply shortlist, then Monte Carlo

  Narrow / standard / wide are wider beams at the same depth, not different evals. The only strength split on the ladder is 0-ply basic vs 0-ply aggressive. `style=prime|race|contact` is an eval mix on those same 14 ids, not 14 extra bots. Omitted style is the default full eval. Rollout rungs still use the default leaf. Calibrate later
- **Bot styles** — prime, race, and contact mixes on the live bot, from a second picker next to the ladder. Board colour themes in the UI are cosmetic, not bot styles
- **Spectator** — bot vs bot. `POST /api/v1/spectate` plays the game and returns playback frames. Optional `seed` and `matchLength`; bots use the cube market. The spectator board shows the cube face and owner
- **Post-game review** — history replay walks the binary log: equity graph, grades, coach tags, and a copyable XGID of any step. Play from here starts a live session from that frame; pasting the XGID does the same
- **Seeded games** — `POST /api/v1/game/start` takes an optional `seed` that fixes the dice stream (same seed, same rolls, including the opening). Omitted or null picks a random seed. The seed stays on the live session; history does not store it. Result card: seed in the stats row, **Copy seed**, **Rematch (same dice)**; the export PNG includes the seed. XGID bar: **Seed** and **Play seed**
- **Resign** — ends the game as a loss for the human at single, gammon, or backgammon (cube × 1/2/3) and rates it. A backgammon is rejected if the human has no checker in the opponent's home or on the bar

### History and improvement

- **Game history** — SQLite (`~/.pip/pip.db`, or `PIP_DB`). Each game’s moves are a custom binary log (`internal/gamelog`, magic `PIP1`, current version 6): turns, passes, cube actions (double / take / drop / no-double) with grades, cubeless equity, roll luck, and the candidate list. v1–v5 logs still decode. `GET /api/v1/history` filters by bot, result (`win` / `loss` / `resigned`), date, and minimum grade; `GET /api/v1/history/{id}` returns the decoded log plus cube and match when the log is v5 or later
- **Personal blunder bank** — doubtful-or-worse decisions, kept in the browser (`localStorage`) and scheduled with FSRS-4.5. Drill mode replays those cards on the board
- **Coach skill tags** — each graded decision is tagged from the play (hit, prime, race, bear off, anchor, and the rest). History summarises accuracy and average loss per tag
- **Checker PR** — average equity loss on your checker decisions, ×1000 (lower is better), from the saved log. Not a match PR
- **Glicko-2** — one rating (rating, RD, volatility) for the human and for every ladder bot, in SQLite. A finished game, including a resign, updates both sides. `GET /api/v1/ratings` is the table plus head-to-head; `GET /api/v1/bots` is the ladder with ratings; `GET /api/v1/ratings/human/history` is the human rating after each rated game (`rating_history`). Human prior is 1500 / RD 350; bots start on ladder priors (RD 80) until calibrated
- **`calibrate`** — `backend/cmd/calibrate` plays bot-vs-bot money games and writes those Glicko-2 ratings back to the same database
- **Opening trainer** — **Openings** in the more menu (`/openings`) drills the 15 non-double money-play rolls. `GET /api/v1/trainer/opening` serves the book from Go (`index=0…14`, or `d1` and `d2`): legal moves, preferred play, alternatives, and a one-line note. The page grades the play against preferred / alternatives
- **Match file import** — History → **Import match**. `POST /api/v1/import/xg` accepts an XGID sequence or XG text dump. `POST /api/v1/import/mat` accepts Jellyfish/GNU `.mat` text, replays each checker play through the rules engine, grades White (player 1 / bottom), and stores unrated history (`source: import`). Cube actions in `.mat` files are skipped (cubeless grading at cube 1); a drop ends the game. Binary `.xg` is not parsed.
- **Theme packs** — ranked quiz `family` filter and PackPicker (holding, backgame, prime, blitz, race, opening). Colour themes are not packs. Untagged seedquiz rows only appear when family is omitted
- **User accounts and cloud sync** (planned). Game history and ratings are already on the backend SQLite; the blunder bank is local to the browser. There are no accounts

### Cube and match

Shipped. Money play is the default; 7-point Crawford matches are opt-in.

- Money at cube 1 stays cubeless. Matches and a turned money cube use cubeful leaves (Janowski + MET)
- Live play is Jacoby on, beavers off. Imported money XGID rules bits are honored
- Cube actions (double / take / drop / no-double) use the same grade bands as checker play
- Glicko-2 updates once per money game or finished match
- The board shows the cube face and owner in live play, analyze, and spectator

### Limits today

- Live **Double** / **Roll** are shipped; there is no take/drop chrome when the bot offers the cube
- Checker search is still cubeless; the cube on the board is the live stake, not a cubeful search
- No user accounts. The blunder bank lives in the browser; game history and ratings live in the backend SQLite database

### Explicit non-goals

- Real-time multiplayer or live table play against other humans
- Tournament hosting or clocked human–human matches
- Social feed, no human-vs-human ladder, chat, or friends list
- Replacing a full bot client UI ecosystem (e.g. full GNU Backgammon desktop suite)

---

## 4. User flows

### A. Analyze a position

1. Paste an XGID to start from that position, or keep playing  
2. `POST /api/v1/analyze` ranks the legal plays (cubeless equity, loss, grade)  
3. In a live game the grade comes back after you move or act on the cube (`lastGrade`: label, loss, rank, best; cube actions add `kind`, `cubeAction`, `bestAction`)  
4. The saved log keeps the candidate list for review

### B. Quiz mode

1. Load a curated position from `GET /api/v1/quiz/next?source=ranked`
2. Hide rankings  
3. User plays a full legal move  
4. Reveal rank of their move, equity loss, and top alternatives  
5. Drill updates the FSRS card in the blunder bank. The quiz endpoint only returns the grade  

### C. Play a bot

1. Choose bot strength and **Money** or **7-pt** (Crawford)  
2. Play a full game. Sit as White or Black. Dice follow the session seed. Cube actions are live  
3. Bot replies with a legal move from its ladder policy  
4. Game ends → result, cubeless equity, rating delta. Grade counts live on the saved game  
5. Review any move, drill it from the blunder bank, or load the position again  

### D. Review session

1. Open history  
2. Filter by grade, date, result, or bot  
3. Step the log, Play from here, or paste a copied XGID and play on from there  

---

## 5. Domain model

```
Position   — checkers, bar, borne off, dice, whose turn, cube, match score, XGID
Move       — checker plays (from→to). Empty plays are a pass. Cube action (double / take / drop / no-double)
Analysis   — cubeless or cubeful candidates: move, equity, loss vs best, W/G/BG, grade
Decision   — one human checker or cube choice in the game log: played vs best, loss, grade, candidates
Session    — the live server game: human (White or Black) vs one ladder bot, dice seed, cube, optional match
Bot        — ladder id (1–14), label, Glicko-2 rating
Game       — saved row: bot, result, binary move log, ending equity, cube, match
Rating     — Glicko-2 rating, RD, volatility for the human and for each ladder bot
```

**Move grades** (equity loss for the side that moved; a loss strictly below the cut takes that label). This is the only table. `GET /api/v1/config/grades` serves it. Doubtful or worse is the blunder-bank cutoff.

| Class    | Equity loss |
|----------|-------------|
| Top      | < 0.01      |
| Good     | < 0.02      |
| Doubtful | < 0.04      |
| Error    | < 0.08      |
| Blunder  | otherwise   |

---

## 6. Architecture

```
┌─────────────────────┐         HTTP / JSON          ┌─────────────────────┐
│  SvelteKit (frontend)│  ←─────────────────────────→ │  Go API (backend)    │
│  board UI, drill,    │                               │  rules, cube, match  │
│  spectator, history  │                               │  cubeless eval       │
│  blunder bank (local)│                               │  0–4 ply, SQLite     │
└─────────────────────┘                               └─────────────────────┘
```

### Frontend (`frontend/`)

- SvelteKit + TypeScript
- Board rendering, click-to-move, and drag. Legal moves come from the server
- Live play, history replay, ratings, spectator, and the blunder-bank drill
- Blunder bank and its FSRS schedule live in `localStorage`. Game history and ratings live on the server

### Backend (`backend/`)

- Go HTTP API
- Rules engine: legal moves, apply move, XGID parse/serialize including cube and match
- In-house engine in `internal/bg`: static eval (basic, aggressive, full), cubeless W/G/BG and money equity, cubeful leaves (Janowski + MET) for matches and a turned money cube, 0–4 ply search, Monte Carlo rollouts. No-contact all-home races use a one-sided bear-off rolls-to-go table (`bearoffdb.go`, built once at first use; cheaper than embedding ~3–6 MB). Gammons stay on the first-off EPC estimate. Bots use the search. Live checker grades use `ply1-plus` (`GradeReference`) for every opponent; omitted-depth `/analyze` stays static
- Bot player: the 14-level ladder (`bot_levels.go`)
- Game session is server-side (`internal/game`). Human is White by default, or Black via `humanColor`. Optional dice seed
- SQLite (`internal/db`): games, Glicko-2 ratings, pair stats, `rating_history`. `cmd/calibrate` fills bot ratings from bot-vs-bot games

### API surface

Routes as registered in `backend/internal/api/server.go`.

| Method | Path | Purpose |
|--------|------|---------|
| GET    | `/health` | Liveness |
| POST   | `/api/v1/game/start` | Start a game vs a ladder bot; optional dice `seed`, `matchLength`, `humanColor`, and `style` |
| GET    | `/api/v1/game/{id}` | Current game state |
| POST   | `/api/v1/game/{id}/move` | Human move; server answers with the bot |
| POST   | `/api/v1/game/{id}/double` | Offer the cube before rolling; the bot takes or drops |
| POST   | `/api/v1/game/{id}/roll` | Roll after a cube decision |
| POST   | `/api/v1/game/{id}/take` | Take a bot double |
| POST   | `/api/v1/game/{id}/drop` | Drop a bot double |
| POST   | `/api/v1/game/{id}/resign` | Resign `{level: 1, 2, or 3}` (single, gammon, backgammon); omitted is a single |
| POST   | `/api/v1/game/xgid` | Start a session from an XGID; optional `humanColor` and `style` |
| POST   | `/api/v1/xgid/encode` | XGID for a live game id |
| POST   | `/api/v1/position/parse` | XGID → position and pip counts; no session |
| POST   | `/api/v1/position/encode` | Position → XGID; no session |
| POST   | `/api/v1/apply` | Apply one full turn → next position; no session |
| GET    | `/api/v1/history` | Saved games; filter by bot, result, dates, minimum grade |
| GET    | `/api/v1/history/{id}` | One game, including the decoded move log |
| POST   | `/api/v1/import/xg` | Import an XGID sequence / XG text dump into unrated history |
| POST   | `/api/v1/import/mat` | Import a `.mat` match into unrated history |
| GET    | `/api/v1/ratings` | Glicko-2 for the human and the ladder, plus head-to-head |
| GET    | `/api/v1/ratings/human/history` | Human rating after each rated game |
| GET    | `/api/v1/bots` | Ladder ids, labels, and ratings |
| GET    | `/api/v1/config/grades` | The grade bands in §5 |
| GET    | `/api/v1/trainer/opening` | Legal moves for a non-double opening roll (`d1`, `d2`) |
| POST   | `/api/v1/moves` | Legal moves for a position |
| POST   | `/api/v1/analyze` | Ranked cubeless-money moves, losses, and grades. Omitted `depth` is static; a ladder id ranks with that bot's search |
| POST   | `/api/v1/quiz/answer` | Grade one played turn, or a cube action. Checker rating changes only for an active checker bank position |
| GET    | `/api/v1/quiz/next?source=mine` | A saved human decision from history |
| GET    | `/api/v1/quiz/next?source=bot` | A saved bot decision from history |
| GET    | `/api/v1/quiz/next?source=mixed` | A saved human or bot decision from history |
| GET    | `/api/v1/quiz/next?source=ranked` | A curated ranked-quiz position from the database; optional `tier` and `family` |
| GET    | `/api/v1/quiz/next?kind=cube` | A curated cube-trainer position (`mode=cube` is the same). The body hides the market |
| GET    | `/api/v1/quiz/rating` | Current quiz rating and chronological attempt history |
| POST   | `/api/v1/spectate` | Bot-vs-bot playback frames. Optional `seed` and `matchLength`; frames include cube fields |

### Tech notes

- **Analysis / bot engine:** in-house, same package. Bots are a ladder over that search (depth, beam, and rollouts). Live move grades and omitted-depth `/analyze` use the static cubeless eval. A `depth` on `/analyze` ranks with the matching bot's search. GradeBands are unchanged. See open question 1 — not signed off.
- **CORS:** the API allows any origin (`Access-Control-Allow-Origin: *`).
- **Deploy:** static or node SvelteKit build + single Go binary; same-origin reverse proxy is ideal.
- **Storage:** SQLite for games and ratings now. Accounts and cloud sync are (planned). The blunder bank stays in the browser.

---

## 7. Repo layout

```
PIP/
├── IDEA.md           # this document
├── Makefile
├── go.work
├── frontend/         # SvelteKit app
└── backend/          # Go module (github.com/Elliot727/pip-backend)
```

---

## 8. Open questions

1. Which analysis engine, and license constraints?

   The build uses the in-house Go engine in `backend/internal/bg` (static eval, 0–4 ply search, Monte Carlo rollouts, one-sided bear-off DB). No GNU/XG license. That looks like the answer. Pending Elliot's confirmation in the PR.

2. How are bot strength levels defined (search depth, rollout length, noise on equity, fixed error rate)?

   The build uses the 14-level ladder in `bot_levels.go` (listed in §3): depth, beam, eval, and Monte Carlo, not equity noise or a fixed error rate. That looks like the answer. Pending Elliot's confirmation in the PR.

3. Match equity vs money game defaults for analysis and bots?

   Money at cube 1 stays cubeless. Matches and turned-cube money use cubeful checker leaves (Janowski + MET). Cube actions (double/take/drop) remain a separate path. 7-point Crawford matches are opt-in; Jacoby on, beavers off for live play (imported money XGID rules bits are honored); Glicko-2 updates once per match.

4. Mobile board UX: click-only vs drag?

   The shipped board is click-to-move and drag. Destinations still come from the server's legal list.

5. Should legal-move generation run client-side for snappiness, with server as source of truth?

   The server generates legal moves (`POST /api/v1/moves`, and `legalMoves` on the live game). The client only highlights from that list.

6. Bot game state: fully server-side sessions vs client-held state with server only for bot-move?

   Sessions are server-side (`internal/game`), and the finished game is written to SQLite. The client keeps a display copy for animation.

---

## 9. Name

**Pip** — the pip count is the race metric every serious player lives by; the product is about counting and choosing better under that pressure.
