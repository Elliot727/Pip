// Package gamelog defines a versioned binary recording of a Pip game.
//
// Wire format v1 ("PIP1"):
//
//	Header (16 bytes):
//	  magic[4]     = 'P','I','P','1'
//	  version u8   = 1
//	  flags u8     = bit0 money(0)/match(1) reserved
//	  first  u8    = 1 white, 2 black
//	  botLvl u8    = 2 → 2-ply hard
//	  openW  u8    = opening die white (1-6)
//	  openB  u8    = opening die black (1-6)
//	  reserved[6]  v5: analysis, matchLen, scoreW, scoreB, humanSide, 0
//	  humanSide (file byte 14): 0 unknown (=White), 1 White, 2 Black. No version bump.
//
//	Then zero or more events:
//	  kind u8
//	    1 = turn: side u8, d1 u8, d2 u8, n u8, n×(from u8,to u8), equity_milli i16 LE
//	        v4 also: after luck, 5×u16 LE cubeless W/G/BG/g/bg (×1000, White POV)
//	        and the same 5×u16 after each candidate's loss.
//	    2 = pass: side u8, d1 u8, d2 u8
//	    3 = end:  winner u8 (1/2/0), equity_milli i16 LE
//	        v5 also: points u8, cube u8, owner u8 (0 centre, 1 white, 2 black)
//	    4 = double (v5): side u8, cube u8 (value before take), owner u8
//	    5 = take   (v5): side u8 (taker), cube u8 (new value), owner u8
//	    6 = drop   (v5): side u8 (dropper), cube u8, owner u8, points u8
//	    7 = no-double (v6): side u8, cube u8, owner u8
//	        v6 cube kinds 4–7 also: decision u8, best u8,
//	        best_eq i16, played_eq i16, loss u16,
//	        no_double i16, double_take i16, double_pass i16 (all LE)
//
// from/to: 0 = bar (from) or off (to), 1-24 = points. Same as the live API.
package gamelog

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/Elliot727/pip-backend/internal/bg"
)

const (
	Magic     = "PIP1"
	VersionV1 = 1
	VersionV2 = 2
	VersionV3 = 3
	VersionV4 = 4
	VersionV5 = 5
	VersionV6 = 6

	KindTurn     = 1
	KindPass     = 2
	KindEnd      = 3
	KindDouble   = 4
	KindTake     = 5
	KindDrop     = 6
	KindNoDouble = 7

	SideWhite = 1
	SideBlack = 2

	// FlagMatch is header flags bit0: 0 money, 1 match.
	FlagMatch = 1

	cubeBestNoDouble = 1
	cubeBestDouble   = 2
	cubeBestTake     = 3
	cubeBestDrop     = 4
)

type Header struct {
	Version     uint8 `json:"version"`
	Flags       uint8 `json:"flags"`
	First       uint8 `json:"first"` // who moved first
	BotLevel    uint8 `json:"botLevel"`
	OpenW       uint8 `json:"openW"`
	OpenB       uint8 `json:"openB"`
	Analysis    uint8 `json:"analysis,omitempty"` // 1 = full static checker analysis v1
	MatchLength uint8 `json:"matchLength,omitempty"`
	ScoreWhite  uint8 `json:"scoreWhite,omitempty"`
	ScoreBlack  uint8 `json:"scoreBlack,omitempty"`
	// HumanSide is file byte 14: 0 unknown (legacy, treat as White), 1 White, 2 Black.
	HumanSide uint8 `json:"humanSide,omitempty"`
}

// EffectiveHumanSide is the colour reviews treat as "you".
// Unknown (0) and White (1) are White; 2 is Black.
func (h Header) EffectiveHumanSide() uint8 {
	if h.HumanSide == SideBlack {
		return SideBlack
	}
	return SideWhite
}

// MatchInfo is the JSON match block history export reads.
type MatchInfo struct {
	Length     int  `json:"length"`
	ScoreWhite int  `json:"scoreWhite"`
	ScoreBlack int  `json:"scoreBlack"`
	Crawford   bool `json:"crawford,omitempty"`
	Game       int  `json:"game,omitempty"`
	Over       bool `json:"over,omitempty"`
}

func (h Header) Match() *MatchInfo {
	if h.MatchLength == 0 {
		return nil
	}
	return &MatchInfo{
		Length:     int(h.MatchLength),
		ScoreWhite: int(h.ScoreWhite),
		ScoreBlack: int(h.ScoreBlack),
	}
}

func CubeOwnerName(o uint8) string {
	switch o {
	case SideWhite:
		return "white"
	case SideBlack:
		return "black"
	default:
		return "centre"
	}
}

// CubeFromLog is the cube face after the last cube/end event, or 1 centred.
func CubeFromLog(log *Log) (value int, owner uint8) {
	value = 1
	if log == nil {
		return
	}
	for _, e := range log.Events {
		switch e.Kind {
		case KindDouble, KindTake, KindDrop, KindEnd:
			if e.Cube > 0 {
				value = int(e.Cube)
				owner = e.Owner
			}
		}
	}
	return
}

type Play struct {
	From uint8 `json:"from"`
	To   uint8 `json:"to"`
}

type Candidate struct {
	Plays           []Play `json:"plays"`
	EquityMilli     int16  `json:"equityMilli"`
	LossMilli       uint16 `json:"lossMilli"`
	WinMilli        uint16 `json:"winMilli,omitempty"`
	GammonMilli     uint16 `json:"gammonMilli,omitempty"`
	BgMilli         uint16 `json:"bgMilli,omitempty"`
	LoseGammonMilli uint16 `json:"loseGammonMilli,omitempty"`
	LoseBgMilli     uint16 `json:"loseBgMilli,omitempty"`
}

type Event struct {
	Kind              uint8       `json:"kind"` // 1 turn 2 pass 3 end 4 double 5 take 6 drop 7 no-double
	Side              uint8       `json:"side,omitempty"`
	D1                uint8       `json:"d1,omitempty"`
	D2                uint8       `json:"d2,omitempty"`
	Plays             []Play      `json:"plays,omitempty"`
	EquityMilli       int16       `json:"equityMilli,omitempty"`       // ×1000, white POV
	EquityBeforeMilli int16       `json:"equityBeforeMilli,omitempty"` // ×1000, white POV
	DeltaMilli        int16       `json:"deltaMilli,omitempty"`        // after - before, ×1000
	Decision          bool        `json:"decision,omitempty"`          // true when the mover had >1 legal full move
	BestEquityMilli   int16       `json:"bestEquityMilli,omitempty"`
	PlayedEquityMilli int16       `json:"playedEquityMilli,omitempty"`
	LossMilli         uint16      `json:"lossMilli,omitempty"`
	LuckMilli         int16       `json:"luckMilli,omitempty"`
	WinMilli          uint16      `json:"winMilli,omitempty"`
	GammonMilli       uint16      `json:"gammonMilli,omitempty"`
	BgMilli           uint16      `json:"bgMilli,omitempty"`
	LoseGammonMilli   uint16      `json:"loseGammonMilli,omitempty"`
	LoseBgMilli       uint16      `json:"loseBgMilli,omitempty"`
	Candidates        []Candidate `json:"candidates,omitempty"`
	Winner            uint8       `json:"winner,omitempty"`
	Cube              uint8       `json:"cube,omitempty"`   // 1–64
	Owner             uint8       `json:"owner,omitempty"`  // 0 centre, 1 white, 2 black
	Points            uint8       `json:"points,omitempty"` // match/money points for drop or end
	CubeAction        string      `json:"cubeAction,omitempty"`
	BestAction        string      `json:"bestAction,omitempty"`
	NoDoubleMilli     int16       `json:"noDoubleMilli,omitempty"`
	DoubleTakeMilli   int16       `json:"doubleTakeMilli,omitempty"`
	DoublePassMilli   int16       `json:"doublePassMilli,omitempty"`
}

func knownVersion(v uint8) bool {
	return v >= VersionV1 && v <= VersionV6
}

func IsCubeKind(k uint8) bool {
	return k == KindDouble || k == KindTake || k == KindDrop || k == KindNoDouble
}

func CubeActionForKind(kind uint8) string {
	switch kind {
	case KindDouble:
		return bg.CubePlayedDouble
	case KindTake:
		return bg.CubePlayedTake
	case KindDrop:
		return bg.CubePlayedDrop
	case KindNoDouble:
		return bg.CubePlayedNoDouble
	default:
		return ""
	}
}

func cubeBestCode(s string) uint8 {
	switch s {
	case bg.CubePlayedDouble:
		return cubeBestDouble
	case bg.CubePlayedTake:
		return cubeBestTake
	case bg.CubePlayedDrop:
		return cubeBestDrop
	default:
		return cubeBestNoDouble
	}
}

func cubeBestString(code uint8) string {
	switch code {
	case cubeBestDouble:
		return bg.CubePlayedDouble
	case cubeBestTake:
		return bg.CubePlayedTake
	case cubeBestDrop:
		return bg.CubePlayedDrop
	default:
		return bg.CubePlayedNoDouble
	}
}

// OwnerFromCube maps a live cube owner onto the log's 0/1/2 byte.
func OwnerFromCube(o bg.CubeOwner) uint8 {
	switch o {
	case bg.CubeWhite:
		return SideWhite
	case bg.CubeBlack:
		return SideBlack
	default:
		return 0
	}
}

type Log struct {
	Header Header  `json:"header"`
	Events []Event `json:"events"`
}

func SideFromColor(c bg.Color) uint8 {
	if c == bg.Black {
		return SideBlack
	}
	return SideWhite
}

func ColorFromSide(s uint8) bg.Color {
	if s == SideBlack {
		return bg.Black
	}
	return bg.White
}

func EquityMilli(eq float64) int16 {
	v := int(eq * 1000)
	if v > 32767 {
		v = 32767
	}
	if v < -32768 {
		v = -32768
	}
	return int16(v)
}

func LossMilli(loss float64) uint16 {
	v := int(loss*1000 + 0.5)
	if v < 0 {
		v = 0
	}
	if v > 65535 {
		v = 65535
	}
	return uint16(v)
}

func ProbMilli(p float64) uint16 {
	v := int(p*1000 + 0.5)
	if v < 0 {
		v = 0
	}
	if v > 1000 {
		v = 1000
	}
	return uint16(v)
}

func writeU16LE(w *bytes.Buffer, v uint16) {
	var em [2]byte
	binary.LittleEndian.PutUint16(em[:], v)
	_, _ = w.Write(em[:])
}

func writeI16LE(w *bytes.Buffer, v int16) {
	writeU16LE(w, uint16(v))
}

func readI16LE(r *bytes.Reader) (int16, error) {
	v, err := readU16LE(r)
	return int16(v), err
}

func writeCubeGrade(w *bytes.Buffer, e Event) {
	if e.Decision {
		_ = w.WriteByte(1)
	} else {
		_ = w.WriteByte(0)
	}
	_ = w.WriteByte(cubeBestCode(e.BestAction))
	writeI16LE(w, e.BestEquityMilli)
	writeI16LE(w, e.PlayedEquityMilli)
	writeU16LE(w, e.LossMilli)
	writeI16LE(w, e.NoDoubleMilli)
	writeI16LE(w, e.DoubleTakeMilli)
	writeI16LE(w, e.DoublePassMilli)
}

func readCubeGrade(r *bytes.Reader, e *Event) error {
	flags, err := r.ReadByte()
	if err != nil {
		return err
	}
	e.Decision = flags&1 != 0
	best, err := r.ReadByte()
	if err != nil {
		return err
	}
	e.BestAction = cubeBestString(best)
	if e.BestEquityMilli, err = readI16LE(r); err != nil {
		return err
	}
	if e.PlayedEquityMilli, err = readI16LE(r); err != nil {
		return err
	}
	if e.LossMilli, err = readU16LE(r); err != nil {
		return err
	}
	if e.NoDoubleMilli, err = readI16LE(r); err != nil {
		return err
	}
	if e.DoubleTakeMilli, err = readI16LE(r); err != nil {
		return err
	}
	e.DoublePassMilli, err = readI16LE(r)
	return err
}

func readU16LE(r *bytes.Reader) (uint16, error) {
	var em [2]byte
	if _, err := io.ReadFull(r, em[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(em[:]), nil
}

func writeProbs(w *bytes.Buffer, win, g, bg, lg, lbg uint16) {
	writeU16LE(w, win)
	writeU16LE(w, g)
	writeU16LE(w, bg)
	writeU16LE(w, lg)
	writeU16LE(w, lbg)
}

func readProbs(r *bytes.Reader) (win, g, bg, lg, lbg uint16, err error) {
	if win, err = readU16LE(r); err != nil {
		return
	}
	if g, err = readU16LE(r); err != nil {
		return
	}
	if bg, err = readU16LE(r); err != nil {
		return
	}
	if lg, err = readU16LE(r); err != nil {
		return
	}
	lbg, err = readU16LE(r)
	return
}

func PlaysFromBG(ps []bg.Play) []Play {
	out := make([]Play, len(ps))
	for i, p := range ps {
		out[i] = Play{From: uint8(p.From), To: uint8(p.To)}
	}
	return out
}

func Encode(h Header, events []Event) ([]byte, error) {
	if !knownVersion(h.Version) {
		h.Version = VersionV5
	}
	buf := bytes.NewBuffer(make([]byte, 0, 16+len(events)*12))
	buf.WriteString(Magic)
	_ = buf.WriteByte(h.Version)
	_ = buf.WriteByte(h.Flags)
	_ = buf.WriteByte(h.First)
	_ = buf.WriteByte(h.BotLevel)
	_ = buf.WriteByte(h.OpenW)
	_ = buf.WriteByte(h.OpenB)
	pad := []byte{h.Analysis, 0, 0, 0, 0, 0}
	if h.Version >= VersionV5 {
		pad[1] = h.MatchLength
		pad[2] = h.ScoreWhite
		pad[3] = h.ScoreBlack
	}
	pad[4] = h.HumanSide
	buf.Write(pad) // reserved to 16 bytes total

	for _, e := range events {
		if err := writeEvent(buf, e, h.Version); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func writeEvent(w *bytes.Buffer, e Event, version uint8) error {
	if err := w.WriteByte(e.Kind); err != nil {
		return err
	}
	switch e.Kind {
	case KindTurn:
		_ = w.WriteByte(e.Side)
		_ = w.WriteByte(e.D1)
		_ = w.WriteByte(e.D2)
		n := len(e.Plays)
		if n > 255 {
			return fmt.Errorf("too many plays")
		}
		_ = w.WriteByte(byte(n))
		for _, p := range e.Plays {
			_ = w.WriteByte(p.From)
			_ = w.WriteByte(p.To)
		}
		var em [2]byte
		binary.LittleEndian.PutUint16(em[:], uint16(e.EquityMilli))
		_, _ = w.Write(em[:])
		if version >= VersionV2 {
			binary.LittleEndian.PutUint16(em[:], uint16(e.EquityBeforeMilli))
			_, _ = w.Write(em[:])
			binary.LittleEndian.PutUint16(em[:], uint16(e.DeltaMilli))
			_, _ = w.Write(em[:])
			if e.Decision {
				_ = w.WriteByte(1)
			} else {
				_ = w.WriteByte(0)
			}
		}
		if version >= VersionV3 {
			binary.LittleEndian.PutUint16(em[:], uint16(e.BestEquityMilli))
			_, _ = w.Write(em[:])
			binary.LittleEndian.PutUint16(em[:], uint16(e.PlayedEquityMilli))
			_, _ = w.Write(em[:])
			binary.LittleEndian.PutUint16(em[:], e.LossMilli)
			_, _ = w.Write(em[:])
			binary.LittleEndian.PutUint16(em[:], uint16(e.LuckMilli))
			_, _ = w.Write(em[:])
			if version >= VersionV4 {
				writeProbs(w, e.WinMilli, e.GammonMilli, e.BgMilli, e.LoseGammonMilli, e.LoseBgMilli)
			}
			if len(e.Candidates) > 255 {
				return fmt.Errorf("too many candidates")
			}
			_ = w.WriteByte(byte(len(e.Candidates)))
			for _, c := range e.Candidates {
				if len(c.Plays) > 255 {
					return fmt.Errorf("too many candidate plays")
				}
				_ = w.WriteByte(byte(len(c.Plays)))
				for _, p := range c.Plays {
					_ = w.WriteByte(p.From)
					_ = w.WriteByte(p.To)
				}
				binary.LittleEndian.PutUint16(em[:], uint16(c.EquityMilli))
				_, _ = w.Write(em[:])
				binary.LittleEndian.PutUint16(em[:], c.LossMilli)
				_, _ = w.Write(em[:])
				if version >= VersionV4 {
					writeProbs(w, c.WinMilli, c.GammonMilli, c.BgMilli, c.LoseGammonMilli, c.LoseBgMilli)
				}
			}
		}
	case KindPass:
		_ = w.WriteByte(e.Side)
		_ = w.WriteByte(e.D1)
		_ = w.WriteByte(e.D2)
	case KindEnd:
		_ = w.WriteByte(e.Winner)
		var em [2]byte
		binary.LittleEndian.PutUint16(em[:], uint16(e.EquityMilli))
		_, _ = w.Write(em[:])
		if version >= VersionV5 {
			_ = w.WriteByte(e.Points)
			_ = w.WriteByte(e.Cube)
			_ = w.WriteByte(e.Owner)
		}
	case KindDouble, KindTake, KindNoDouble:
		if e.Kind == KindNoDouble && version < VersionV6 {
			return fmt.Errorf("cube event kind %d requires v6", e.Kind)
		}
		if version < VersionV5 {
			return fmt.Errorf("cube event kind %d requires v5", e.Kind)
		}
		_ = w.WriteByte(e.Side)
		_ = w.WriteByte(e.Cube)
		_ = w.WriteByte(e.Owner)
		if version >= VersionV6 {
			writeCubeGrade(w, e)
		}
	case KindDrop:
		if version < VersionV5 {
			return fmt.Errorf("cube event kind %d requires v5", e.Kind)
		}
		_ = w.WriteByte(e.Side)
		_ = w.WriteByte(e.Cube)
		_ = w.WriteByte(e.Owner)
		_ = w.WriteByte(e.Points)
		if version >= VersionV6 {
			writeCubeGrade(w, e)
		}
	default:
		return fmt.Errorf("unknown event kind %d", e.Kind)
	}
	return nil
}

func Decode(data []byte) (*Log, error) {
	if len(data) < 16 {
		return nil, fmt.Errorf("truncated header")
	}
	if string(data[0:4]) != Magic {
		return nil, fmt.Errorf("bad magic")
	}
	h := Header{
		Version:   data[4],
		Flags:     data[5],
		First:     data[6],
		BotLevel:  data[7],
		OpenW:     data[8],
		OpenB:     data[9],
		Analysis:  data[10],
		HumanSide: data[14],
	}
	if !knownVersion(h.Version) {
		return nil, fmt.Errorf("unsupported version %d", h.Version)
	}
	if h.Version >= VersionV5 {
		h.MatchLength = data[11]
		h.ScoreWhite = data[12]
		h.ScoreBlack = data[13]
	}
	r := bytes.NewReader(data[16:])
	var events []Event
	for {
		e, err := readEvent(r, h.Version)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return &Log{Header: h, Events: events}, nil
}

func readEvent(r *bytes.Reader, version uint8) (Event, error) {
	kind, err := r.ReadByte()
	if err != nil {
		return Event{}, err
	}
	e := Event{Kind: kind}
	switch kind {
	case KindTurn:
		e.Side, _ = r.ReadByte()
		e.D1, _ = r.ReadByte()
		e.D2, _ = r.ReadByte()
		n, err := r.ReadByte()
		if err != nil {
			return Event{}, err
		}
		e.Plays = make([]Play, n)
		for i := 0; i < int(n); i++ {
			e.Plays[i].From, _ = r.ReadByte()
			e.Plays[i].To, err = r.ReadByte()
			if err != nil {
				return Event{}, err
			}
		}
		var em [2]byte
		if _, err := io.ReadFull(r, em[:]); err != nil {
			return Event{}, err
		}
		e.EquityMilli = int16(binary.LittleEndian.Uint16(em[:]))
		if version >= VersionV2 {
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.EquityBeforeMilli = int16(binary.LittleEndian.Uint16(em[:]))
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.DeltaMilli = int16(binary.LittleEndian.Uint16(em[:]))
			flags, err := r.ReadByte()
			if err != nil {
				return Event{}, err
			}
			e.Decision = flags&1 != 0
		}
		if version >= VersionV3 {
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.BestEquityMilli = int16(binary.LittleEndian.Uint16(em[:]))
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.PlayedEquityMilli = int16(binary.LittleEndian.Uint16(em[:]))
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.LossMilli = binary.LittleEndian.Uint16(em[:])
			if _, err := io.ReadFull(r, em[:]); err != nil {
				return Event{}, err
			}
			e.LuckMilli = int16(binary.LittleEndian.Uint16(em[:]))
			if version >= VersionV4 {
				e.WinMilli, e.GammonMilli, e.BgMilli, e.LoseGammonMilli, e.LoseBgMilli, err = readProbs(r)
				if err != nil {
					return Event{}, err
				}
			}
			nc, err := r.ReadByte()
			if err != nil {
				return Event{}, err
			}
			e.Candidates = make([]Candidate, int(nc))
			for i := range e.Candidates {
				np, err := r.ReadByte()
				if err != nil {
					return Event{}, err
				}
				e.Candidates[i].Plays = make([]Play, int(np))
				for j := range e.Candidates[i].Plays {
					e.Candidates[i].Plays[j].From, err = r.ReadByte()
					if err != nil {
						return Event{}, err
					}
					e.Candidates[i].Plays[j].To, err = r.ReadByte()
					if err != nil {
						return Event{}, err
					}
				}
				if _, err := io.ReadFull(r, em[:]); err != nil {
					return Event{}, err
				}
				e.Candidates[i].EquityMilli = int16(binary.LittleEndian.Uint16(em[:]))
				if _, err := io.ReadFull(r, em[:]); err != nil {
					return Event{}, err
				}
				e.Candidates[i].LossMilli = binary.LittleEndian.Uint16(em[:])
				if version >= VersionV4 {
					e.Candidates[i].WinMilli, e.Candidates[i].GammonMilli, e.Candidates[i].BgMilli, e.Candidates[i].LoseGammonMilli, e.Candidates[i].LoseBgMilli, err = readProbs(r)
					if err != nil {
						return Event{}, err
					}
				}
			}
		}
	case KindPass:
		e.Side, _ = r.ReadByte()
		e.D1, _ = r.ReadByte()
		e.D2, err = r.ReadByte()
		if err != nil {
			return Event{}, err
		}
	case KindEnd:
		e.Winner, err = r.ReadByte()
		if err != nil {
			return Event{}, err
		}
		var em [2]byte
		if _, err := io.ReadFull(r, em[:]); err != nil {
			return Event{}, err
		}
		e.EquityMilli = int16(binary.LittleEndian.Uint16(em[:]))
		if version >= VersionV5 {
			if e.Points, err = r.ReadByte(); err != nil {
				return Event{}, err
			}
			if e.Cube, err = r.ReadByte(); err != nil {
				return Event{}, err
			}
			if e.Owner, err = r.ReadByte(); err != nil {
				return Event{}, err
			}
		}
	case KindDouble, KindTake, KindNoDouble:
		if kind == KindNoDouble && version < VersionV6 {
			return Event{}, fmt.Errorf("unknown kind %d", kind)
		}
		if version < VersionV5 {
			return Event{}, fmt.Errorf("unknown kind %d", kind)
		}
		if e.Side, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		if e.Cube, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		if e.Owner, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		e.CubeAction = CubeActionForKind(kind)
		if version >= VersionV6 {
			if err := readCubeGrade(r, &e); err != nil {
				return Event{}, err
			}
		}
	case KindDrop:
		if version < VersionV5 {
			return Event{}, fmt.Errorf("unknown kind %d", kind)
		}
		if e.Side, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		if e.Cube, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		if e.Owner, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		if e.Points, err = r.ReadByte(); err != nil {
			return Event{}, err
		}
		e.CubeAction = CubeActionForKind(kind)
		if version >= VersionV6 {
			if err := readCubeGrade(r, &e); err != nil {
				return Event{}, err
			}
		}
	default:
		return Event{}, fmt.Errorf("unknown kind %d", kind)
	}
	return e, nil
}
