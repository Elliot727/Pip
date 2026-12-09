package bg

import "math/rand/v2"

// SpectatorFrame is a paint-ready position after one bot turn or cube action.
type SpectatorFrame struct {
	Points    [25]int8 `json:"points"`
	BarWhite  int8     `json:"barWhite"`
	BarBlack  int8     `json:"barBlack"`
	OffWhite  int8     `json:"offWhite"`
	OffBlack  int8     `json:"offBlack"`
	Side      string   `json:"side"`
	Dice      [2]int8  `json:"dice"`
	Plays     []Play   `json:"plays"`
	PipWhite  int      `json:"pipWhite"`
	PipBlack  int      `json:"pipBlack"`
	CubeValue int8     `json:"cubeValue"`
	CubeOwner string   `json:"cubeOwner"`
	// Event is empty for a checker play, "double" after a take, "drop" after a pass.
	Event string `json:"event,omitempty"`
}

type SpectatorMatch struct {
	WhiteName   string           `json:"whiteName"`
	BlackName   string           `json:"blackName"`
	Winner      string           `json:"winner"`
	Seed        int64            `json:"seed"`
	MatchLength int              `json:"matchLength"`
	ScoreWhite  int              `json:"scoreWhite"`
	ScoreBlack  int              `json:"scoreBlack"`
	Crawford    bool             `json:"crawford"`
	Frames      []SpectatorFrame `json:"frames"`
}

// SpectatorOpts is POST /api/v1/spectate. A nil Seed picks a random one.
// MatchLength 0 is money. A positive length is one match game at 0–0.
type SpectatorOpts struct {
	Seed        *int64
	MatchLength int
}

// PlaySpectatorMatch runs a bot-vs-bot game with cube decisions and returns
// compact playback frames. Dice and Random/Rollout choices follow Seed.
// Callers must validate MatchLength with ValidMatchLength.
func PlaySpectatorMatch(whiteBot, blackBot Bot, opts SpectatorOpts) SpectatorMatch {
	chosen := rand.Int64()
	if opts.Seed != nil {
		chosen = *opts.Seed
	}
	u := uint64(chosen)
	diceRNG := rand.New(rand.NewPCG(u, u^0x9e3779b97f4a7c15))
	botRNG := rand.New(rand.NewPCG(u, u^0xd1b54a32d192ed03))
	roll := func() int8 { return int8(diceRNG.IntN(6) + 1) }

	b := NewStartingBoard()
	if opts.MatchLength > 0 {
		b.MatchLength = opts.MatchLength
		b.Crawford = CrawfordNow(opts.MatchLength, 0, 0, false)
	}

	var dW, dB int8
	for dW == dB {
		dW, dB = roll(), roll()
	}
	if dW > dB {
		b.Turn = White
		b.SetDice(dW, dB)
	} else {
		b.Turn = Black
		b.SetDice(dB, dW)
	}

	frames := make([]SpectatorFrame, 0, 96)
	appendFrame := func(event string, dice [2]int8, plays []Play) {
		cv := b.CubeValue
		if cv < 1 {
			cv = 1
		}
		frames = append(frames, SpectatorFrame{
			Points:    b.Points,
			BarWhite:  b.BarWhite,
			BarBlack:  b.BarBlack,
			OffWhite:  b.OffWhite,
			OffBlack:  b.OffBlack,
			Side:      b.Turn.String(),
			Dice:      dice,
			Plays:     append([]Play(nil), plays...),
			PipWhite:  b.PipCount(White),
			PipBlack:  b.PipCount(Black),
			CubeValue: cv,
			CubeOwner: b.CubeOwner.String(),
			Event:     event,
		})
	}

	award := func(w Color, points int) {
		if b.MatchLength <= 0 || w == None {
			return
		}
		if w == White {
			b.ScoreWhite += points
			return
		}
		b.ScoreBlack += points
	}

	endWinner := func() Color {
		w := b.Winner()
		if w == None {
			if b.PipCount(White) <= b.PipCount(Black) {
				w = White
			} else {
				w = Black
			}
		}
		if b.MatchLength > 0 {
			award(w, b.MatchPoints(w))
		}
		return w
	}

	const maxPlies = 400
	for ply := 0; ply < maxPlies; ply++ {
		if b.Winner() != None {
			break
		}

		if !b.rolled() {
			if canOfferCube(&b) {
				d := EvaluateCube(&b)
				if d.Action == ActionDoubleTake || d.Action == ActionDoublePass {
					if err := b.OfferDouble(b.Turn, None); err == nil {
						if d.Action == ActionDoublePass {
							winner, points, err := b.DropResult(b.Turn)
							if err == nil {
								award(winner, points)
								appendFrame("drop", [2]int8{}, nil)
								return spectatorResult(whiteBot, blackBot, chosen, b, winner, frames)
							}
						} else if err := b.TakeDouble(b.Turn); err == nil {
							appendFrame("double", [2]int8{}, nil)
						}
					}
				}
			}
			b.SetDice(roll(), roll())
		}

		dice := b.Dice
		moves := b.LegalMoves()
		var m Move
		if len(moves) > 0 && !(len(moves) == 1 && len(moves[0].Plays) == 0) {
			bot := whiteBot
			if b.Turn != White {
				bot = blackBot
			}
			m = bot.choose(b, botRNG)
			if len(m.Plays) > 0 {
				b.ApplyMoveForced(m)
			}
		}
		appendFrame("", dice, m.Plays)
		if b.Winner() != None {
			break
		}
		b.Turn = b.Turn.Opp()
		b.Dice = [2]int8{}
		b.Remaining = nil
	}

	w := endWinner()
	return spectatorResult(whiteBot, blackBot, chosen, b, w, frames)
}

func spectatorResult(whiteBot, blackBot Bot, seed int64, b Board, winner Color, frames []SpectatorFrame) SpectatorMatch {
	return SpectatorMatch{
		WhiteName:   whiteBot.Name(),
		BlackName:   blackBot.Name(),
		Winner:      winner.String(),
		Seed:        seed,
		MatchLength: b.MatchLength,
		ScoreWhite:  b.ScoreWhite,
		ScoreBlack:  b.ScoreBlack,
		Crawford:    b.Crawford,
		Frames:      frames,
	}
}

// PlayMatch runs a full headless money game: whiteBot as White, blackBot as Black.
// Returns the winner color and approximate ply count. Uses fast math/rand dice
// (not crypto) — fine for rating calibration volume.
func PlayMatch(whiteBot, blackBot Bot) (winner Color, plies int) {
	return playMatch(whiteBot, blackBot, nil, nil)
}

// PlayMatchSeeded is calibration-only deterministic play. diceSeed controls an
// independent dice stream so a colour-swapped pair can reuse exactly the same
// rolls; botSeed controls Random choices and Rollout simulations separately.
func PlayMatchSeeded(whiteBot, blackBot Bot, diceSeed, botSeed uint64) (winner Color, plies int) {
	r := PlayMatchSeededOpts(whiteBot, blackBot, diceSeed, botSeed, PlayOpts{})
	return r.Winner, r.Plies
}

// PlayOpts selects cubeful money or a Crawford match for calibration.
// The zero value is cubeless money, which keeps the published Glicko priors.
type PlayOpts struct {
	Cube        bool // doubling cube via EvaluateCube. Implied when MatchLength > 0.
	MatchLength int  // 0 is money; 7 is the live match. Crawford is on.
}

// PlayResult is one calibrated money game or one finished Crawford match.
type PlayResult struct {
	Winner     Color
	Plies      int
	Games      []Color // each game winner; money is one entry
	ScoreWhite int
	ScoreBlack int
}

func seededRNGs(diceSeed, botSeed uint64) (diceRNG, botRNG *rand.Rand) {
	diceRNG = rand.New(rand.NewPCG(diceSeed, diceSeed^0x9e3779b97f4a7c15))
	botRNG = rand.New(rand.NewPCG(botSeed, botSeed^0xd1b54a32d192ed03))
	return diceRNG, botRNG
}

// PlayMatchSeededOpts is PlayMatchSeeded with a cube and/or a match length.
func PlayMatchSeededOpts(whiteBot, blackBot Bot, diceSeed, botSeed uint64, opts PlayOpts) PlayResult {
	diceRNG, botRNG := seededRNGs(diceSeed, botSeed)
	if opts.MatchLength <= 0 && !opts.Cube {
		w, p := playMatch(whiteBot, blackBot, diceRNG, botRNG)
		return PlayResult{Winner: w, Plies: p, Games: []Color{w}}
	}
	return playCubeful(whiteBot, blackBot, diceRNG, botRNG, opts)
}

func playMatch(whiteBot, blackBot Bot, diceRNG, botRNG *rand.Rand) (winner Color, plies int) {
	roll := func() int8 {
		if diceRNG != nil {
			return int8(diceRNG.IntN(6) + 1)
		}
		return int8(rand.IntN(6) + 1)
	}
	b := NewStartingBoard()

	// Opening: one die each; higher plays both (standard).
	var dW, dB int8
	for {
		dW = roll()
		dB = roll()
		if dW != dB {
			break
		}
	}
	if dW > dB {
		b.Turn = White
		b.SetDice(dW, dB)
	} else {
		b.Turn = Black
		b.SetDice(dB, dW)
	}

	const maxPlies = 400
	for plies = 0; plies < maxPlies; plies++ {
		if w := b.Winner(); w != None {
			return w, plies
		}
		if len(b.Remaining) == 0 {
			b.SetDice(roll(), roll())
		}
		moves := b.LegalMoves()
		if len(moves) == 0 || (len(moves) == 1 && len(moves[0].Plays) == 0) {
			b.Remaining = nil
			b.Turn = b.Turn.Opp()
			continue
		}
		var bot Bot
		if b.Turn == White {
			bot = whiteBot
		} else {
			bot = blackBot
		}
		m := bot.choose(b, botRNG)
		if len(m.Plays) == 0 {
			b.Remaining = nil
			b.Turn = b.Turn.Opp()
			continue
		}
		b.ApplyMoveForced(m)
		if w := b.Winner(); w != None {
			return w, plies + 1
		}
		b.Turn = b.Turn.Opp()
		// next side rolls fresh on loop
	}

	// Pathological long game: award lower pip count
	if b.PipCount(White) <= b.PipCount(Black) {
		return White, plies
	}
	return Black, plies
}

func playCubeful(whiteBot, blackBot Bot, diceRNG, botRNG *rand.Rand, opts PlayOpts) PlayResult {
	cube := opts.Cube || opts.MatchLength > 0
	length := opts.MatchLength
	if length < 0 {
		length = 0
	}
	roll := func() int8 {
		if diceRNG != nil {
			return int8(diceRNG.IntN(6) + 1)
		}
		return int8(rand.IntN(6) + 1)
	}
	if length <= 0 {
		w, plies, addW, addB := playOneCubeful(whiteBot, blackBot, roll, botRNG, 0, 0, 0, false, cube)
		return PlayResult{Winner: w, Plies: plies, Games: []Color{w}, ScoreWhite: addW, ScoreBlack: addB}
	}

	var sw, sb, plies int
	crawford, post := CrawfordNow(length, 0, 0, false), false
	games := make([]Color, 0, length)
	for sw < length && sb < length {
		w, p, addW, addB := playOneCubeful(whiteBot, blackBot, roll, botRNG, length, sw, sb, crawford, cube)
		games = append(games, w)
		plies += p
		sw += addW
		sb += addB
		crawford, post = advanceMatchCrawford(length, sw, sb, crawford, post)
	}
	winner := White
	if sb > sw {
		winner = Black
	}
	return PlayResult{Winner: winner, Plies: plies, Games: games, ScoreWhite: sw, ScoreBlack: sb}
}

// advanceMatchCrawford is the next game's Crawford flag after a finished
// game, matching live session.go: once Crawford (or post-Crawford) has been
// played, later games stay post-Crawford even if someone is still one-away.
func advanceMatchCrawford(length, white, black int, crawford, post bool) (nextCrawford, nextPost bool) {
	if crawford || post {
		return false, true
	}
	return CrawfordNow(length, white, black, false), false
}

func playOneCubeful(whiteBot, blackBot Bot, roll func() int8, botRNG *rand.Rand, matchLength, scoreW, scoreB int, crawford, cube bool) (winner Color, plies, addW, addB int) {
	b := NewStartingBoard()
	b.MatchLength = matchLength
	b.ScoreWhite = scoreW
	b.ScoreBlack = scoreB
	b.Crawford = crawford

	var dW, dB int8
	for {
		dW = roll()
		dB = roll()
		if dW != dB {
			break
		}
	}
	if dW > dB {
		b.Turn = White
		b.SetDice(dW, dB)
	} else {
		b.Turn = Black
		b.SetDice(dB, dW)
	}

	finish := func(w Color, points, n int) (Color, int, int, int) {
		if points < 1 {
			points = 1
		}
		if w == White {
			return w, n, points, 0
		}
		return w, n, 0, points
	}
	pointsFor := func(w Color) int {
		if matchLength > 0 {
			return b.MatchPoints(w)
		}
		return b.MoneyPoints(w)
	}

	const maxPlies = 400
	for plies = 0; plies < maxPlies; plies++ {
		if w := b.Winner(); w != None {
			return finish(w, pointsFor(w), plies)
		}
		if !b.rolled() {
			if cube {
				if over, w := decideCube(&b); over {
					return finish(w, b.CubeStake(), plies)
				}
			}
			b.SetDice(roll(), roll())
		}
		moves := b.LegalMoves()
		if len(moves) == 0 || (len(moves) == 1 && len(moves[0].Plays) == 0) {
			clearRoll(&b)
			b.Turn = b.Turn.Opp()
			continue
		}
		bot := whiteBot
		if b.Turn == Black {
			bot = blackBot
		}
		m := bot.choose(b, botRNG)
		if len(m.Plays) == 0 {
			clearRoll(&b)
			b.Turn = b.Turn.Opp()
			continue
		}
		b.ApplyMoveForced(m)
		if w := b.Winner(); w != None {
			return finish(w, pointsFor(w), plies+1)
		}
		clearRoll(&b)
		b.Turn = b.Turn.Opp()
	}

	w := White
	if b.PipCount(White) > b.PipCount(Black) {
		w = Black
	}
	return finish(w, b.CubeStake(), plies)
}

func clearRoll(b *Board) {
	b.Dice = [2]int8{}
	b.Remaining = nil
}

// decideCube offers if the market says double-take or double-pass.
// A pass ends the game for the current stake; a take turns the cube
// and the doubler then rolls.
func decideCube(b *Board) (over bool, winner Color) {
	d := EvaluateCube(b)
	if d.Action != ActionDoubleTake && d.Action != ActionDoublePass {
		return false, None
	}
	if err := b.OfferDouble(b.Turn, None); err != nil {
		return false, None
	}
	if d.Action == ActionDoubleTake {
		_ = b.TakeDouble(b.Turn)
		return false, None
	}
	w, _, err := b.DropResult(b.Turn)
	if err != nil {
		return false, None
	}
	return true, w
}
