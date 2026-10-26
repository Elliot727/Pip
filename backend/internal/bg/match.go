package bg

import "math/rand/v2"

// SpectatorFrame is a paint-ready position after one bot turn.
type SpectatorFrame struct {
	Points   [25]int8 `json:"points"`
	BarWhite int8     `json:"barWhite"`
	BarBlack int8     `json:"barBlack"`
	OffWhite int8     `json:"offWhite"`
	OffBlack int8     `json:"offBlack"`
	Side     string   `json:"side"`
	Dice     [2]int8  `json:"dice"`
	Plays    []Play   `json:"plays"`
	PipWhite int      `json:"pipWhite"`
	PipBlack int      `json:"pipBlack"`
}

type SpectatorMatch struct {
	WhiteName string           `json:"whiteName"`
	BlackName string           `json:"blackName"`
	Winner    string           `json:"winner"`
	Frames    []SpectatorFrame `json:"frames"`
}

// PlaySpectatorMatch runs a bot-vs-bot game and returns compact playback frames.
func PlaySpectatorMatch(whiteBot, blackBot Bot) SpectatorMatch {
	b := NewStartingBoard()
	var dW, dB int8
	for dW == dB {
		dW, dB = int8(rand.IntN(6)+1), int8(rand.IntN(6)+1)
	}
	if dW > dB {
		b.Turn = White
		b.SetDice(dW, dB)
	} else {
		b.Turn = Black
		b.SetDice(dB, dW)
	}
	frames := make([]SpectatorFrame, 0, 96)
	for ply := 0; ply < 400; ply++ {
		if b.Winner() != None {
			break
		}
		dice := b.Dice
		moves := b.LegalMoves()
		var m Move
		if len(moves) > 0 && !(len(moves) == 1 && len(moves[0].Plays) == 0) {
			if b.Turn == White {
				m = whiteBot.Choose(b)
			} else {
				m = blackBot.Choose(b)
			}
			if len(m.Plays) > 0 {
				b.ApplyMoveForced(m)
			}
		}
		side := b.Turn.String()
		frames = append(frames, SpectatorFrame{Points: b.Points, BarWhite: b.BarWhite, BarBlack: b.BarBlack, OffWhite: b.OffWhite, OffBlack: b.OffBlack, Side: side, Dice: dice, Plays: append([]Play(nil), m.Plays...), PipWhite: b.PipCount(White), PipBlack: b.PipCount(Black)})
		if b.Winner() != None {
			break
		}
		b.Turn = b.Turn.Opp()
		b.SetDice(int8(rand.IntN(6)+1), int8(rand.IntN(6)+1))
	}
	w := b.Winner()
	if w == None {
		if b.PipCount(White) <= b.PipCount(Black) {
			w = White
		} else {
			w = Black
		}
	}
	return SpectatorMatch{WhiteName: whiteBot.Name(), BlackName: blackBot.Name(), Winner: w.String(), Frames: frames}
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
	diceRNG := rand.New(rand.NewPCG(diceSeed, diceSeed^0x9e3779b97f4a7c15))
	botRNG := rand.New(rand.NewPCG(botSeed, botSeed^0xd1b54a32d192ed03))
	return playMatch(whiteBot, blackBot, diceRNG, botRNG)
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
