package rating

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"time"

	_ "embed"

	"github.com/Elliot727/pip-backend/internal/db"
)

//go:embed ladder_calibrated.json
var ladderCalibratedJSON []byte

// LadderPriorsFile is the JSON written by `calibrate -write-priors`.
type LadderPriorsFile struct {
	Version      int                       `json:"version"`
	Rules        string                    `json:"rules"`
	CalibratedAt string                    `json:"calibratedAt"`
	Bots         map[string]LadderBotPrior `json:"bots"`
}

// LadderBotPrior is one ladder bot's Glicko-2 row in the shipped file.
type LadderBotPrior struct {
	Rating float64 `json:"rating"`
	RD     float64 `json:"rd"`
	Vol    float64 `json:"vol"`
	Games  int     `json:"games"`
}

var embeddedLadder LadderPriorsFile

func init() {
	f, err := ParseLadderPriors(ladderCalibratedJSON)
	if err != nil {
		panic("ladder_calibrated.json: " + err.Error())
	}
	embeddedLadder = f
	db.BotPrior = func(id string) (r, rd, vol float64, ok bool) {
		p, ok := priorForID(id)
		if !ok {
			return 0, 0, 0, false
		}
		return p.R, p.RD, p.Vol, true
	}
}

// ParseLadderPriors decodes a -write-priors JSON document.
func ParseLadderPriors(raw []byte) (LadderPriorsFile, error) {
	var f LadderPriorsFile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return LadderPriorsFile{}, err
	}
	if f.Version != 1 {
		return LadderPriorsFile{}, fmt.Errorf("ladder priors version %d, want 1", f.Version)
	}
	if f.Bots == nil {
		return LadderPriorsFile{}, fmt.Errorf("ladder priors missing bots")
	}
	return f, nil
}

func priorForID(id string) (Rating, bool) {
	d, ok := DiffFromBotID(id)
	if !ok {
		return Rating{}, false
	}
	p, ok := embeddedLadder.Bots[d.String()]
	if !ok {
		return Rating{}, false
	}
	vol := p.Vol
	if vol == 0 {
		vol = DefaultVolatility
	}
	return Rating{R: p.Rating, RD: p.RD, Vol: vol}, true
}

// ExportLadderPriors writes the current bot rows as -write-priors JSON.
func ExportLadderPriors(database *db.DB, path, rules string) error {
	players, err := database.ListRatings()
	if err != nil {
		return err
	}
	f := LadderPriorsFile{
		Version:      1,
		Rules:        rules,
		CalibratedAt: time.Now().UTC().Format("2006-01-02"),
		Bots:         map[string]LadderBotPrior{},
	}
	for _, p := range players {
		if p.Kind != "bot" {
			continue
		}
		d, ok := DiffFromBotID(p.ID)
		if !ok {
			continue
		}
		f.Bots[d.String()] = LadderBotPrior{
			Rating: p.Rating,
			RD:     p.RD,
			Vol:    p.Volatility,
			Games:  p.Games,
		}
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}
