# Domain glossary

Short definitions with pointers to the code that owns the number. Copied from `origin/main` at commit `65700fb60dfb44e9c634b7e5adda91777fead118`. Grade thresholds must match `bg.GradeBands` at that commit.

## Position and rules

### XGID

eXtreme Gammon / GNU layout: `XGID=<26 pos>:<cubeExp>:<cubeOwner>:<turn>:<dice>:<scoreWhite>:<scoreBlack>:<rules>:<matchLen>:<maxCube>`. Position `[0]` is Black’s bar, `[1–24]` points 1–24 (uppercase White, lowercase Black), `[25]` White’s bar. Cube exponent is log2 of the value (0 = 1 … 6 = 64). Cube owner: 0 centred, 1 White, −1 Black. Turn: 1 White, −1 Black. Dice `"00"` none. Match length 0 is money. On money, rules bits are 0 none, 1 Jacoby, 2 beavers, 3 both. On a match, the same field is the Crawford flag (1 = this game). Max cube is written `10` and ignored on read.

Pointer: `backend/internal/bg/xgid.go`

### Pip count

Race metric: White pips are point number × checkers plus bar × 25; Black uses `(25 − point)` plus bar × 25.

Pointer: `backend/internal/bg/board.go` (`PipCount`)

### Bar

Checkers hit off the board, waiting to re-enter. XGID index 0 (Black) and 25 (White). `from`/`to` 0 in the move API is bar (from) or off (to).

Pointers: `backend/internal/bg/board.go`, `backend/internal/gamelog/format.go`

### Off

Checkers borne off. A side wins when `Off == 15`. XGID infers off as `15 − on board − bar`.

Pointer: `backend/internal/bg/xgid.go` (`DecodeXGID`)

### Crawford

The game when a player first reaches one-away. No doubling. A 1-point match starts Crawford (both are one-away at 0–0). `played` true means that game is already over (post-Crawford).

Pointer: `backend/internal/bg/cube.go` (`CrawfordNow`)

### Post-Crawford

After the Crawford game, while someone is still one-away. The cube is live again. Live play latches this so `CrawfordNow` is not asked again.

Pointers: `backend/internal/bg/cube.go` (`CrawfordNow`); live fields in `backend/internal/game/session.go`; latch in `backend/internal/game/finish.go`

### Jacoby

Money-only: an unturned cube (value 1) scores 1 even for a gammon or backgammon. XGID rules bit 0 (`RuleJacoby = 1`). Live money starts Jacoby on.

Pointers: `backend/internal/bg/cube.go` (`Jacoby`, `MoneyPoints`), `backend/internal/bg/board.go` (`NewStartingBoard` sets `Rules = RuleJacoby`)

### Beaver

Money-only: the taker may redouble immediately to 4×. XGID rules bit 1 (`RuleBeavers = 2`). Live play rejects beavers unless that bit is set on an imported position.

Pointer: `backend/internal/bg/cube.go` (`Beavers`, `OfferDouble`); live reject in `backend/internal/game/cube.go`

### Gammon

Winner has borne off 15 and the loser has borne off 0. Match/money multiplier 2 (unless Jacoby voids it on an unturned money cube).

Pointer: `backend/internal/bg/cube.go` (`scorePoints`)

### Backgammon

A gammon where the loser still has a checker in the winner’s home or on the bar. Multiplier 3.

Pointer: `backend/internal/bg/cube.go` (`scorePoints`, `ResignStake`)

### MET

Match equity table. Woolsey–Heinrich published 1-away through 15-away; homemade fill 16–25. `MaxMatchLength = 25`. Money is match length 0. Longer matches are rejected (`ValidMatchLength`) so `metPre` never clips.

Pointer: `backend/internal/bg/met.go`

### Janowski cube life

Cube-life index `x` in Rick Janowski’s model (0 dead, 1 fully live). Contact default `JanowskiCubeLife = 0.68` (GNU). Races sit lower; long primes higher. Crawford and a stake that already wins the match are dead (`x = 0`).

Pointer: `backend/internal/bg/cube_decision.go`

### Take point

Janowski TP = `(L − 0.5) / (W + L + 0.5x)`. The market `TakePoint` on `CubeDecision`.

Pointer: `backend/internal/bg/cube_decision.go` (`janowskiPoints`)

### Cash point

Janowski CP = `(L + 0.5 + 0.5x) / (W + L + 0.5x)`. The market `CashPoint` on `CubeDecision`.

Pointer: `backend/internal/bg/cube_decision.go` (`janowskiPoints`)

### Cubeless

Checker equity and W/G/BG that ignore the doubling cube. Static eval `Evaluate` is cubeless. Money at cube 1 stays cubeless.

Pointers: `backend/internal/bg/eval.go` (`Evaluate`, `useCubeful`), `backend/internal/bg/analyze.go` (`CandidateAnalysis.Probs`)

### Cubeful

Janowski + MET pricing of no-double / double-take / double-pass. Used in a match, or in money once the cube has been turned. Cube actions: `"no double"`, `"double-take"`, `"double-pass"`, `"too good"`.

Pointer: `backend/internal/bg/cube_decision.go` (`EvaluateCube`, `CubeDecision`)

## Analysis

### Equity

Leaf value of a candidate. Cubeless money, or cubeful in a match / turned-cube money. White’s view in `CandidateAnalysis.Equity`.

Pointer: `backend/internal/bg/analyze.go`

### Loss

Mover’s equity drop versus the best legal candidate. A loss of 0 is the top play. History stores this as milli-equity (`loss × 1000`).

Pointers: `backend/internal/bg/analyze.go` (`CandidateAnalysis.Loss`, `GradeFromMilli`), `frontend/src/lib/grades.ts` (`gradeFromMilli`)

### Rank

1-based index in the ranked candidate list (`1` = best).

Pointer: `backend/internal/bg/analyze.go` (`MoveAnalysis.Rank`)

### Grade bands

Canonical move-grade table, best first. A loss **strictly below** `MaxLoss` takes that label. Blunder has no ceiling (`MaxLoss` nil). Copied from `bg.GradeBands` at `65700fb60dfb44e9c634b7e5adda91777fead118`:

| Label | MaxLoss |
| --- | --- |
| top | 0.01 |
| good | 0.02 |
| doubtful | 0.04 |
| error | 0.08 |
| blunder | (residual) |

Also served by `GET /api/v1/config/grades`. Frontend mirror: `GRADE_BANDS`.

Pointers: `backend/internal/bg/analyze.go`, `backend/internal/api/server.go`, `frontend/src/lib/grades.ts`

### Cube grade

Same five `GradeBands` on cube actions (double, take, drop, no-double). v6 cube events store decision/best, equities, and milli-loss.

Pointer: `backend/internal/gamelog/format.go` (kinds 4–7)

### Checker PR

Average equity loss on **checker decisions**, ×1000 (lower is better). `career.pr = avgLoss * 1000`. Not match performance rating and not per-game equity.

Pointers: `frontend/src/lib/analytics.ts` (`careerFromDetails`), `frontend/src/lib/components/history/HistoryInsights.svelte`

### Roll luck

Best play for the actual roll minus the 36-outcome expectation of the best play. Stored as `luckMilli` on turn events.

Pointer: `backend/internal/bg/analyze.go` (`AnalyzeMove`, `MoveAnalysis.RollLuck`)

### Coach tags

Theme labels on a checker decision: `ESCAPE`, `MAKE A POINT`, `HIT`, `SPLIT`, `BUILD`, `RACE`, `BEAR OFF`, `DOUBLES`, `ENTER FROM BAR`, `ANCHOR`, `PRIME`, `SAFETY`, `BREAK A POINT`, `LEAVE A SHOT`.

Pointer: `frontend/src/lib/coach.ts` (`COACH_TAGS`)

## Training

### Ranked quiz bank

Curated server positions for “find the best play”. Source `ranked` on `GET /api/v1/quiz/next`. Self-play harvest is `mine` / `bot` / `mixed`.

Pointers: `frontend/src/lib/quiz.ts` (`QUIZ_SOURCES`), `backend/internal/db/quiz.go` (`QuizPosition`)

### Tier

Ranked-bank difficulty: `core` or `advanced` only (`CHECK (tier IN ('core', 'advanced'))`). Empty tier draws from both.

Pointers: `backend/internal/db/quiz.go`, `frontend/src/lib/quiz.ts` (`QUIZ_TIERS`)

### Family / packs

Theme pack on a ranked row: `holding`, `backgame`, `prime`, `blitz`, `race`, `opening`. Colour themes in ThemePicker are not packs.

Pointers: `backend/internal/db/quiz.go` (`QuizFamilyNames`), `frontend/src/lib/quiz.ts` (`QUIZ_FAMILIES`), `frontend/src/lib/packs.ts` (`PACK_IDS`)

### Blunder bank

Local FSRS deck of your missed live decisions (`lossMilli` at least the doubtful band). Storage key `pip-blunder-bank-v1`.

Pointer: `frontend/src/lib/blunderBank.ts`

### FSRS

FSRS-4.5 scheduler (open-spaced-repetition). Days internally; `due` is epoch ms. Ratings 1–4 = Again / Hard / Good / Easy. Requested retention 0.9.

Pointer: `frontend/src/lib/fsrs.ts`

### Stability

FSRS memory strength in days. Drives the next interval. Starts at 0 on a new card.

Pointer: `frontend/src/lib/fsrs.ts` (FsrsCard.stability)

### Leech

A card that keeps failing: each Again (`rating === 1`) increments `lapses` and sends the card to `relearning`. Drill surfaces due cards with a high recent Again rate first.

Pointers: `frontend/src/lib/fsrs.ts` (`lapses`), `frontend/src/lib/blunderBank.ts` (`dueCards`, `cardErrorRate`)

### Drill

Playing due blunder-bank cards on the live board (`drillBank` in `+page.svelte` / `dueCards`). Not the ranked quiz.

Pointers: `frontend/src/lib/blunderBank.ts` (`dueCards`), `frontend/src/routes/+page.svelte`

## Ratings

### Glicko-2

Live game rating. Displayed units `R ≈ 1500`, `RD ≈ 350`, volatility `σ`. Defaults: rating 1500, RD 350, volatility 0.06, τ = 0.5. One rating period is a money game or every game in a finished match (`Update` with a result slice). No draws.

Pointer: `backend/internal/rating/glicko2.go`

### RD

Rating deviation. High RD means the rating is uncertain. Idle updates cap RD at 350.

Pointers: `backend/internal/rating/glicko2.go`, `backend/internal/rating/inactivity.go`

### Volatility

Glicko-2 `σ` (`DefaultVolatility = 0.06`). How much the rating is expected to change.

Pointer: `backend/internal/rating/glicko2.go`

### Calibration

Bot-vs-bot Glicko tournament (`cmd/calibrate`). Default cubeless money so published priors stay meaningful. `-cube` is cubeful money; `-match 7` is a 7-point Crawford match.

Pointers: `backend/internal/rating/calibrate.go`, `backend/cmd/calibrate/flags.go`

### Inactivity RD

If a player’s last rating write is older than 7 days, each elapsed week calls `Update(nil)` once (RD grows, capped at 350). Max 200 idle periods.

Pointer: `backend/internal/rating/inactivity.go` (`InactivityPeriod`)

### Quiz rating vs game rating

Quiz rating is Elo on graded answers (`DefaultQuizRating = 1500`, `QuizK = 32`, floor 100), not Glicko. Game rating is Glicko-2 on live results for `HumanID = "human"` and the bot ladder. Calibrate never overwrites the human.

Pointers: `backend/internal/rating/quiz.go`, `backend/internal/rating/glicko2.go`, `backend/internal/rating/ids.go`

## Storage

### Gamelog (`PIP1`)

Binary recording, magic `PIP1`, versions 1–6. 16-byte header: bytes 10–13 are analysis, match length, score White, score Black; **byte 14 is human colour** (PIP-131); byte 15 unused. The AGENTS.md Gamelog bump recipe still says bytes 14–15 unused — that is stale (PIP-126 owns AGENTS.md). Old versions still decode. Current write version is 6.

Pointers: `backend/internal/gamelog/format.go`, `backend/internal/game/record.go`; stale recipe in `AGENTS.md`

### Human side

Who the human played, stored in gamelog header **byte 14**: `0` unknown (legacy, treat as White), `1` White, `2` Black. No version bump. Analytics, blunder bank, coach, and History use `EffectiveHumanSide` / `humanSideOf` — not `ev.side === 1`. Imports persist `0`. JSON on history rows is `"white"` / `"black"`.

Pointers: `backend/internal/gamelog/format.go` (`HumanSide`, `EffectiveHumanSide`), `frontend/src/lib/humanSide.ts` (`humanSideOf`, `isHumanEventSide`)

### Event kinds

`kind` u8 on each event:

| Kind | Name | Since |
| --- | --- | --- |
| 1 | turn | v1 |
| 2 | pass | v1 |
| 3 | end | v1 |
| 4 | double | v5 |
| 5 | take | v5 |
| 6 | drop | v5 |
| 7 | no-double | v6 |

Pointer: `backend/internal/gamelog/format.go` (`KindTurn` … `KindNoDouble`)

### `PIP_DB`

SQLite path. Default ~/.pip/pip.db. Env PIP_DB overrides it for the server, calibrate, and quiz tools.

Pointers: `backend/internal/db/db.go`, `backend/cmd/main.go`

## Bots

### Bot ladder

14 rungs, weakest to strongest (`DiffRandom` … `DiffPly3Rollout`). Canonical ids:

1. `random`
2. `basic`
3. `aggressive`
4. `ply1-narrow`
5. `ply1-full`
6. `ply1-plus`
7. `ply2-narrow`
8. `ply2-full` (default / live “standard”)
9. `ply2-wide`
10. `rollout`
11. `ply3-narrow`
12. `ply3-full`
13. `ply4-narrow`
14. `ply3-rollout`

UI picker groups them in six display tiers (Baseline … Elite); that is not the quiz `tier`.

Pointers: `backend/internal/bg/bot_levels.go` (`Difficulty`, `DifficultyIDs`), `frontend/src/lib/bots.ts`

### Ply

Search depth: 0-ply is static eval of legal moves; 1-ply looks at our replies; 2-ply is root → opponent → us; 3/4-ply go deeper. Rollout adds Monte Carlo.

Pointer: `backend/internal/bg/bot_levels.go` (`choose`)

### Narrow / standard / wide

Beam width at a given ply. For 2-ply, beams increase strictly Narrow < Standard (`ply2-full`) < Wide (`candCap` / `oppCap`).

Pointer: `backend/internal/bg/bot_levels.go` (`choose2PlyDeep` call sites)
