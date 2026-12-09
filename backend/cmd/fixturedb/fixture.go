package main

import (
	"fmt"
	"os"

	"github.com/Elliot727/pip-backend/internal/bg"
	"github.com/Elliot727/pip-backend/internal/db"
	"github.com/Elliot727/pip-backend/internal/game"
	"github.com/Elliot727/pip-backend/internal/gamelog"
)

const (
	quizCoreWant     = 4
	quizAdvancedWant = 4
	quizMaxAttempts  = 20000
)

type stats struct {
	Games int
	Quiz  int
	Cube  int
}

func buildFixture(out string, seed uint64, force bool) (stats, error) {
	var zero stats
	if err := checkOut(out, force); err != nil {
		return zero, err
	}
	removeSQLite(out)

	database, err := db.Open(out)
	if err != nil {
		return zero, err
	}
	defer database.Close()

	store := game.NewStore(database)
	if err := fillLiveGames(store, seed); err != nil {
		return zero, err
	}
	if _, err := store.ImportMAT(sampleMAT); err != nil {
		return zero, fmt.Errorf("import mat: %w", err)
	}
	if err := fillQuizBank(database, seed); err != nil {
		return zero, err
	}
	if err := fillCubeBank(database); err != nil {
		return zero, err
	}

	games, _, err := store.ListHistory(db.HistoryQuery{Limit: db.HistoryMaxLimit})
	if err != nil {
		return zero, err
	}
	quiz, err := database.CountQuizPositions()
	if err != nil {
		return zero, err
	}
	return stats{Games: len(games), Quiz: quiz, Cube: len(cubeSeeds)}, nil
}

func checkOut(out string, force bool) error {
	if out == "" {
		return errOutRequired
	}
	info, err := os.Stat(out)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", out)
	}
	if !force {
		return fmt.Errorf("refusing to overwrite %s (use -force)", out)
	}
	return nil
}

func removeSQLite(path string) {
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
	_ = os.Remove(path + "-journal")
}

func fillLiveGames(store *game.Store, seed uint64) error {
	games := []liveSpec{
		{diff: bg.DiffBasic0, human: bg.White, seed: int64(seed), cube: false},
		{diff: bg.DiffAggressive0, human: bg.Black, seed: int64(seed + 1), cube: false},
		{diff: bg.DiffBasic0, human: bg.White, seed: int64(seed + 2), cube: true},
	}
	for i, spec := range games {
		if err := playLive(store, spec); err != nil {
			return fmt.Errorf("live game %d (%s as %s): %w", i+1, spec.diff, spec.human, err)
		}
	}
	return nil
}

type liveSpec struct {
	diff  bg.Difficulty
	human bg.Color
	seed  int64
	cube  bool
}

func playLive(store *game.Store, spec liveSpec) error {
	seed := spec.seed
	sess, err := store.Start(spec.diff, &seed, 0, spec.human, bg.StyleStandard)
	if err != nil {
		return err
	}
	for ply := 0; ply < 400 && !sess.GameOver; ply++ {
		if sess.PendingDouble != bg.None {
			sess, err = store.Take(sess.ID)
			if err != nil {
				return err
			}
			continue
		}
		if sess.Board.Dice[0] < 1 || sess.Board.Dice[1] < 1 {
			if spec.cube && humanShouldDouble(sess) {
				next, dErr := store.Double(sess.ID)
				if dErr == nil {
					sess = next
					continue
				}
			}
			sess, err = store.Roll(sess.ID)
			if err != nil {
				return err
			}
			continue
		}
		sess, err = store.ApplyHuman(sess.ID, pickHumanMove(sess))
		if err != nil {
			return err
		}
	}
	if !sess.GameOver {
		return fmt.Errorf("did not finish")
	}
	return nil
}

func humanShouldDouble(sess *game.Session) bool {
	if sess.Crawford || sess.PendingDouble != bg.None {
		return false
	}
	if sess.Board.Dice[0] != 0 || sess.Board.Dice[1] != 0 {
		return false
	}
	d := bg.EvaluateCube(&sess.Board)
	return d.Action == bg.ActionDoubleTake || d.Action == bg.ActionDoublePass
}

func pickHumanMove(sess *game.Session) bg.Move {
	moves := sess.Board.LegalMoves()
	if len(moves) == 0 {
		return bg.Move{}
	}
	return moves[0]
}

func fillQuizBank(database *db.DB, seed uint64) error {
	for _, dice := range [][2]int{{2, 1}, {3, 1}, {3, 2}, {4, 1}, {4, 2}, {4, 3}, {5, 1}, {5, 2}, {5, 3}, {5, 4}, {6, 1}, {6, 2}, {6, 3}, {6, 4}, {6, 5}} {
		b := bg.NewStartingBoard()
		b.Turn = bg.White
		b.SetDice(int8(dice[0]), int8(dice[1]))
		if err := database.AddCuratedQuizPosition(bg.EncodeXGID(&b), dice, "core"); err != nil {
			return err
		}
	}
	rows, attempts := generateQuizBank(quizRNG(seed), quizCoreWant, quizAdvancedWant, quizMaxAttempts)
	for _, row := range rows {
		if err := database.AddCuratedQuizPosition(row.XGID, row.Dice, row.Tier); err != nil {
			return err
		}
	}
	if len(rows) < quizCoreWant+quizAdvancedWant {
		return fmt.Errorf("quiz bank: got %d rows after %d attempts, want %d", len(rows), attempts, quizCoreWant+quizAdvancedWant)
	}
	return nil
}

// cubeSeeds are a few researched pre-roll positions already used by the cube
// trainer tests. Generation via cmd/seedcube is the same API; small counts
// keep fixturedb under the -short budget.
var cubeSeeds = []struct {
	XGID   string
	Prompt string
}{
	{XGID: "XGID=----EE-------------ee-----:0:0:1:00:0:0:1:0:10", Prompt: db.CubePromptDouble},
	{XGID: "XGID=----EE-------------ee-----:0:0:1:00:0:0:1:0:10", Prompt: db.CubePromptTake},
	{XGID: "XGID=-b----E-C---eE---c-e----B-:0:0:1:00:0:0:0:0:10", Prompt: db.CubePromptDouble},
	{XGID: "XGID=-A----------------------n-:0:0:1:00:0:0:0:0:10", Prompt: db.CubePromptTake},
}

func fillCubeBank(database *db.DB) error {
	for _, row := range cubeSeeds {
		if err := database.AddQuizCubePosition(row.XGID, row.Prompt); err != nil {
			return err
		}
	}
	return nil
}

func gameFingerprint(g *db.GameDetail) string {
	var b []byte
	b = fmt.Appendf(b, "%s|%s|%d|%s|%s|%s|v%d",
		g.Source, g.BotName, g.BotLevel, g.First, g.Winner, g.Result, g.Log.Header.Version)
	for _, e := range g.Log.Events {
		b = fmt.Appendf(b, "|k%d s%d d%d-%d c%d a=%s best=%s p=%s",
			e.Kind, e.Side, e.D1, e.D2, e.Cube, e.CubeAction, e.BestAction, playsKey(e.Plays))
		if e.Kind == gamelog.KindEnd {
			b = fmt.Appendf(b, " w%d pts%d", e.Winner, e.Points)
		}
	}
	return string(b)
}

func playsKey(plays []gamelog.Play) string {
	out := ""
	for i, p := range plays {
		if i > 0 {
			out += ","
		}
		out += fmt.Sprintf("%d/%d", p.From, p.To)
	}
	return out
}
