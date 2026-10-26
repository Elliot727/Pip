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
| Practice, not ladder | Bots exist to train; there is no human rating ladder or matchmaking |
| Thin frontend | UI in SvelteKit; rules, search, analysis, and bot play live in Go |

---

## 3. Features

### Board and positions

- **Interactive board** — click-to-move (or drag), checkers, bar, home, cube face
- **Position setup + XGID paste** — load/export standard IDs so positions are shareable
- **Legal move generation and highlighting** — only legal destinations after picking a checker (or full move list)

### Analysis and quiz

- **Position analysis** — ranked candidate moves with equity and win/gammon/backgammon probs
- **Quiz mode** — “find the best move” (and optionally “how bad is this alternative?”)
- **Blunder classification** — e.g. trivial / small / blunder / whopper (thresholds tunable)
- **Cube decision trainer** — double / take / drop / beaver

### Bot practice

- **Play full games against bots** — money game and match play
- **Strength levels** — weak → strong (depth, error rate, or engine settings; exact model TBD with analysis engine)
- **Bot styles** (optional themes) — e.g. aggressive cube, passive priming, pure race; not required for every level
- **Post-game review** — walk the game, flag user blunders, reopen any position for deeper analysis
- **Rematch / same seed** — replay the same rolls sequence where useful for deliberate practice

### History and improvement

- **Session history** — attempts, chosen move vs top move, equity loss per attempt
- **Personal blunder bank** — positions you got wrong, spaced repetition
- **PR / skill estimate** from session history and bot results
- **Match file import** (e.g. .mat / XG) → extract quiz positions and review
- **Opening-book and theme packs** — e.g. holding games, backgames
- **User accounts and cloud sync** for history and prefs (local history still works without an account)

### Explicit non-goals

- Real-time multiplayer or live table play against other humans
- Tournament hosting or clocked human–human matches
- Social feed, ratings ladder, chat, or friends list
- Replacing a full bot client UI ecosystem (e.g. full GNU Backgammon desktop suite)

---

## 4. User flows

### A. Analyze a position

1. Open app → board at a default or last position  
2. Paste XGID or set up by hand  
3. Request analysis  
4. See ranked moves + equity deltas  
5. Optionally play the top move and continue (train “what next?”)

### B. Quiz mode

1. Load a position (manual, XGID, or from a built-in set)  
2. Hide rankings  
3. User plays a full legal move  
4. Reveal rank of their move, equity loss, and top alternatives  
5. Log attempt to history  

### C. Play a bot

1. Choose money or match, length, and bot strength (and optional style)  
2. Play full game with normal dice and cube  
3. Bot replies with legal moves from the analysis/bot engine  
4. Game ends → summary (result, equity graph if available, blunder count)  
5. Review any move or dump a position into quiz/analysis  

### D. Review session

1. Open history  
2. Filter by blunder class, date, or bot games  
3. Re-open position and retry, or replay vs bot  

---

## 5. Domain model

```
Position   — board, dice, cube, match score, whose turn, XGID
Move       — sequence of checker plays (from→to), or cube action
Analysis   — ordered candidates: move, equity, W/G/BG probs, depth/source
Attempt    — position id, chosen move, best equity, user equity, class, timestamp
Session    — collection of attempts and/or completed games
Bot        — id, display name, strength, optional style, engine config
Game       — players (user + bot), money/match settings, moves, result
```

**Blunder classes (example thresholds, tunable):**

| Class    | Equity loss (approx.) |
|----------|------------------------|
| Trivial  | < 0.02                |
| Small    | 0.02 – 0.05            |
| Blunder  | 0.05 – 0.10            |
| Whopper  | ≥ 0.10                 |

---

## 6. Architecture

```
┌─────────────────────┐         HTTP / JSON          ┌─────────────────────┐
│  SvelteKit (frontend)│  ←─────────────────────────→ │  Go API (backend)    │
│  board UI, quiz UX   │                               │  rules, moves, eval  │
│  bot play UI         │                               │  bots, XGID, analysis│
│  history (local +    │                               │  game state for bots │
│  optional account)   │                               │                      │
└─────────────────────┘                               └─────────────────────┘
```

### Frontend (`frontend/`)

- SvelteKit + TypeScript
- Board rendering and interaction
- Calls backend for legal moves, analysis, and bot turns
- Local history (IndexedDB / LocalStorage); sync when accounts exist

### Backend (`backend/`)

- Go HTTP API
- Pure rules engine: legal moves, apply move, XGID parse/serialize
- Analysis adapter (engine integration or external process — TBD)
- Bot player: choose move from analysis (or weakened policy for lower strengths)
- Game session for bot matches (stateful enough to track ongoing games)

### API surface

| Method | Path | Purpose |
|--------|------|---------|
| GET    | `/health` | Liveness |
| POST   | `/api/v1/position/parse` | XGID / FEN-like → structured position |
| POST   | `/api/v1/position/encode` | Structured position → XGID |
| POST   | `/api/v1/moves` | Legal moves for position + dice |
| POST   | `/api/v1/analyze` | Ranked moves + equities |
| POST   | `/api/v1/apply` | Apply move → new position |
| POST   | `/api/v1/game/start` | Start bot game (settings + strength) |
| POST   | `/api/v1/game/{id}/move` | User move → new state + bot reply |
| GET    | `/api/v1/game/{id}` | Current game state |
| POST   | `/api/v1/game/{id}/resign` | Resign |

### Tech notes

- **Analysis / bot engine:** same core (e.g. gnubg, eXtreme Gammon-style export, or custom eval). Bots are the analysis engine with selectable strength (full best-move, or intentional weaker play).
- **CORS:** frontend dev server → backend; configure allowed origins in Go.
- **Deploy:** static or node SvelteKit build + single Go binary; same-origin reverse proxy is ideal.
- **Storage:** local history first; SQLite (or similar) on the backend when accounts and cloud sync ship.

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
2. How are bot strength levels defined (search depth, rollout length, noise on equity, fixed error rate)?
3. Match equity vs money game defaults for analysis and bots?
4. Mobile board UX: click-only vs drag?
5. Should legal-move generation run client-side for snappiness, with server as source of truth?
6. Bot game state: fully server-side sessions vs client-held state with server only for bot-move?

---

## 9. Name

**Pip** — the pip count is the race metric every serious player lives by; the product is about counting and choosing better under that pressure.
