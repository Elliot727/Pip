package bg

import (
	"errors"
	"strings"
	"testing"
)

func TestXGIDCubeRoundTrip(t *testing.T) {
	tests := []struct {
		value int8
		owner CubeOwner
		exp   string
		pos   string
	}{
		{1, CubeCentre, "0", "0"},
		{2, CubeWhite, "1", "1"},
		{4, CubeBlack, "2", "-1"},
		{8, CubeCentre, "3", "0"},
		{16, CubeWhite, "4", "1"},
		{32, CubeBlack, "5", "-1"},
		{64, CubeWhite, "6", "1"},
	}
	for _, tc := range tests {
		name := tc.exp + ":" + tc.pos
		t.Run(name, func(t *testing.T) {
			b := NewStartingBoard()
			b.Turn = White
			b.SetDice(3, 1)
			b.CubeValue = tc.value
			b.CubeOwner = tc.owner

			id := EncodeXGID(&b)
			parts := splitXGID(id)
			if len(parts) < 3 || parts[1] != tc.exp || parts[2] != tc.pos {
				t.Fatalf("cube fields %v, want exp %s owner %s (%s)", parts, tc.exp, tc.pos, id)
			}
			got, err := ParseXGID(id)
			if err != nil {
				t.Fatal(err)
			}
			if got.CubeValue != tc.value || got.CubeOwner != tc.owner {
				t.Fatalf("parsed cube %d %s, want %d %s", got.CubeValue, got.CubeOwner, tc.value, tc.owner)
			}
			if again := EncodeXGID(&got); again != id {
				t.Fatalf("round-trip\n got %s\nwant %s", again, id)
			}
		})
	}
}

func TestXGIDCubeRejects(t *testing.T) {
	base := NewStartingBoard()
	base.Turn = White
	id := EncodeXGID(&base)
	tests := []struct {
		name  string
		exp   string
		owner string
	}{
		{name: "past 64", exp: "7", owner: "0"},
		{name: "negative exp", exp: "-1", owner: "0"},
		{name: "blank exp", exp: "", owner: "0"},
		{name: "owner 2", exp: "1", owner: "2"},
		{name: "owner text", exp: "1", owner: "x"},
		{name: "owned 1-cube white", exp: "0", owner: "1"},
		{name: "owned 1-cube black", exp: "0", owner: "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parts := splitXGID(id)
			parts[1] = tc.exp
			parts[2] = tc.owner
			if _, err := ParseXGID("XGID=" + joinXGID(parts)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
	var b Board
	if err := b.SetCube(1, "white"); err == nil {
		t.Fatal("SetCube accepted an owned 1-cube")
	}
	if err := b.SetCube(1, "centre"); err != nil {
		t.Fatal(err)
	}
}

func TestCubeTransitions(t *testing.T) {
	fresh := func(turn Color, value int8, owner CubeOwner) Board {
		b := NewStartingBoard()
		b.Turn = turn
		b.CubeValue = value
		b.CubeOwner = owner
		return b
	}
	tests := []struct {
		name    string
		board   Board
		rolled  bool
		pending Color
		run     func(b *Board, pending Color) (Color, int, error)
		wantErr string
		value   int8
		owner   CubeOwner
		winner  Color
		points  int
	}{
		{
			name:  "double then take hands the cube to the taker at 2x",
			board: fresh(White, 1, CubeCentre),
			run: func(b *Board, pending Color) (Color, int, error) {
				if err := b.OfferDouble(White, pending); err != nil {
					return None, 0, err
				}
				return None, 0, b.TakeDouble(White)
			},
			value: 2,
			owner: CubeBlack,
		},
		{
			name:  "black doubles and white takes",
			board: fresh(Black, 4, CubeBlack),
			run: func(b *Board, pending Color) (Color, int, error) {
				if err := b.OfferDouble(Black, pending); err != nil {
					return None, 0, err
				}
				return None, 0, b.TakeDouble(Black)
			},
			value: 8,
			owner: CubeWhite,
		},
		{
			name:  "take at 32 reaches 64",
			board: fresh(White, 32, CubeCentre),
			run: func(b *Board, pending Color) (Color, int, error) {
				if err := b.OfferDouble(White, pending); err != nil {
					return None, 0, err
				}
				return None, 0, b.TakeDouble(White)
			},
			value: 64,
			owner: CubeBlack,
		},
		{
			name:    "drop ends the game at the current value",
			board:   fresh(White, 4, CubeWhite),
			pending: White,
			run: func(b *Board, pending Color) (Color, int, error) {
				return b.DropResult(pending)
			},
			value:  4,
			owner:  CubeWhite,
			winner: White,
			points: 4,
		},
		{
			name:    "drop of a centred cube scores 1",
			board:   fresh(Black, 1, CubeCentre),
			pending: Black,
			run: func(b *Board, pending Color) (Color, int, error) {
				return b.DropResult(pending)
			},
			value:  1,
			owner:  CubeCentre,
			winner: Black,
			points: 1,
		},
		{
			name:  "wrong owner",
			board: fresh(White, 2, CubeBlack),
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			wantErr: "you do not own the cube",
			value:   2,
			owner:   CubeBlack,
		},
		{
			name:   "after rolling",
			board:  fresh(White, 1, CubeCentre),
			rolled: true,
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			wantErr: "double only before rolling",
			value:   1,
			owner:   CubeCentre,
		},
		{
			name:    "beaver",
			board:   fresh(White, 2, CubeBlack),
			pending: Black,
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			wantErr: "beavers are not allowed",
			value:   2,
			owner:   CubeBlack,
		},
		{
			name: "beaver when bit set",
			board: func() Board {
				b := fresh(White, 1, CubeCentre)
				b.Rules = RuleBeavers
				return b
			}(),
			pending: Black,
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			value: 1,
			owner: CubeCentre,
		},
		{
			name: "beaver at 32 cannot go past 64",
			board: func() Board {
				b := fresh(White, 32, CubeBlack)
				b.Rules = RuleJacoby | RuleBeavers
				return b
			}(),
			pending: Black,
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			wantErr: "cube cannot go past 64",
			value:   32,
			owner:   CubeBlack,
		},
		{
			name:  "past 64",
			board: fresh(White, 64, CubeWhite),
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(White, pending)
			},
			wantErr: "cube cannot go past 64",
			value:   64,
			owner:   CubeWhite,
		},
		{
			name:  "not your turn",
			board: fresh(White, 1, CubeCentre),
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.OfferDouble(Black, pending)
			},
			wantErr: "not your turn",
			value:   1,
			owner:   CubeCentre,
		},
		{
			name:  "take with nothing pending",
			board: fresh(White, 2, CubeCentre),
			run: func(b *Board, pending Color) (Color, int, error) {
				return None, 0, b.TakeDouble(None)
			},
			wantErr: "no double is pending",
			value:   2,
			owner:   CubeCentre,
		},
		{
			name:  "drop with nothing pending",
			board: fresh(White, 2, CubeCentre),
			run: func(b *Board, pending Color) (Color, int, error) {
				return b.DropResult(None)
			},
			wantErr: "no double is pending",
			value:   2,
			owner:   CubeCentre,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.board
			if tc.rolled {
				b.SetDice(4, 2)
			}
			winner, points, err := tc.run(&b, tc.pending)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || !errors.Is(err, ErrIllegalCube) {
					t.Fatalf("err %v, want %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if b.CubeValue != tc.value || b.CubeOwner != tc.owner {
				t.Fatalf("cube %d %s, want %d %s", b.CubeValue, b.CubeOwner, tc.value, tc.owner)
			}
			if winner != tc.winner || points != tc.points {
				t.Fatalf("winner %s points %d, want %s %d", winner, points, tc.winner, tc.points)
			}
		})
	}
}

func TestMoneyPointsJacoby(t *testing.T) {
	gammon := func(cube int8, owner CubeOwner) Board {
		b := Board{OffWhite: 15, CubeValue: cube, CubeOwner: owner, Rules: RuleJacoby}
		b.Points[12] = -15
		return b
	}
	backgammon := func(cube int8, owner CubeOwner) Board {
		b := Board{OffWhite: 15, CubeValue: cube, CubeOwner: owner, Rules: RuleJacoby}
		b.Points[2] = -1
		b.Points[12] = -14
		return b
	}
	single := func(cube int8, owner CubeOwner) Board {
		b := Board{OffWhite: 15, OffBlack: 1, CubeValue: cube, CubeOwner: owner, Rules: RuleJacoby}
		b.Points[12] = -14
		return b
	}
	blackGammon := func(cube int8) Board {
		b := Board{OffBlack: 15, CubeValue: cube, CubeOwner: CubeBlack, Rules: RuleJacoby}
		b.Points[13] = 15
		return b
	}
	tests := []struct {
		name   string
		board  Board
		winner Color
		want   int
	}{
		{name: "jacoby gammon with a centred cube scores 1", board: gammon(1, CubeCentre), winner: White, want: 1},
		{name: "jacoby backgammon with a centred cube scores 1", board: backgammon(1, CubeCentre), winner: White, want: 1},
		{name: "unset cube gammon scores 1", board: gammon(0, CubeCentre), winner: White, want: 1},
		{name: "gammon at 2 scores 4", board: gammon(2, CubeWhite), winner: White, want: 4},
		{name: "backgammon at 2 scores 6", board: backgammon(2, CubeBlack), winner: White, want: 6},
		{name: "single at 4 scores 4", board: single(4, CubeWhite), winner: White, want: 4},
		{name: "single at 1 scores 1", board: single(1, CubeCentre), winner: White, want: 1},
		{name: "black gammon at 8 scores 16", board: blackGammon(8), winner: Black, want: 16},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.board.MoneyPoints(tc.winner); got != tc.want {
				t.Fatalf("points %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMoneyPointsHonorsRules(t *testing.T) {
	gammon := func(rules int) Board {
		b := Board{OffWhite: 15, CubeValue: 1, CubeOwner: CubeCentre, Rules: rules}
		b.Points[12] = -15
		return b
	}
	tests := []struct {
		name  string
		rules int
		want  int
	}{
		{name: "no bits: centred gammon is 2", rules: 0, want: 2},
		{name: "jacoby: centred gammon is 1", rules: RuleJacoby, want: 1},
		{name: "beavers only: centred gammon is 2", rules: RuleBeavers, want: 2},
		{name: "both: centred gammon is 1", rules: RuleJacoby | RuleBeavers, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := gammon(tc.rules)
			if got := b.MoneyPoints(White); got != tc.want {
				t.Fatalf("points %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMatchPointsNoJacoby(t *testing.T) {
	gammon := func(cube int8, owner CubeOwner) Board {
		b := Board{OffWhite: 15, CubeValue: cube, CubeOwner: owner}
		b.Points[12] = -15
		return b
	}
	backgammon := func(cube int8) Board {
		b := Board{OffWhite: 15, CubeValue: cube, CubeOwner: CubeWhite}
		b.Points[2] = -1
		b.Points[12] = -14
		return b
	}
	single := func(cube int8) Board {
		b := Board{OffWhite: 15, OffBlack: 1, CubeValue: cube, CubeOwner: CubeBlack}
		b.Points[12] = -14
		return b
	}
	tests := []struct {
		name   string
		board  Board
		winner Color
		want   int
	}{
		{name: "centred gammon scores 2", board: gammon(1, CubeCentre), winner: White, want: 2},
		{name: "unset cube gammon scores 2", board: gammon(0, CubeCentre), winner: White, want: 2},
		{name: "gammon at 2 scores 4", board: gammon(2, CubeWhite), winner: White, want: 4},
		{name: "backgammon at 4 scores 12", board: backgammon(4), winner: White, want: 12},
		{name: "single at 8 scores 8", board: single(8), winner: White, want: 8},
		{name: "black gammon at 2 scores 4", board: func() Board {
			b := Board{OffBlack: 15, CubeValue: 2, CubeOwner: CubeBlack}
			b.Points[13] = 15
			return b
		}(), winner: Black, want: 4},
		{name: "unfinished scores 0", board: NewStartingBoard(), winner: White, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.board.MatchPoints(tc.winner); got != tc.want {
				t.Fatalf("points %d, want %d", got, tc.want)
			}
		})
	}
}

func TestResignStake(t *testing.T) {
	opening := NewStartingBoard()
	home := Board{Points: [25]int8{}, CubeValue: 2}
	home.Points[6] = 15
	home.Points[19] = -15
	tests := []struct {
		name    string
		board   Board
		loser   Color
		level   int
		want    int
		wantErr string
	}{
		{name: "opening single", board: opening, loser: White, level: 1, want: 1},
		{name: "opening gammon", board: opening, loser: White, level: 2, want: 2},
		{name: "opening backgammon", board: opening, loser: White, level: 3, want: 3},
		{name: "cube 2 gammon", board: home, loser: White, level: 2, want: 4},
		{name: "illegal backgammon", board: home, loser: White, level: 3, wantErr: "backgammon"},
		{name: "level 0", board: opening, loser: White, level: 0, wantErr: "1, 2, or 3"},
		{name: "level 4", board: opening, loser: White, level: 4, wantErr: "1, 2, or 3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.board.ResignStake(tc.loser, tc.level)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("stake %d err %v, want %d", got, err, tc.want)
			}
		})
	}
}

func TestCrawfordNow(t *testing.T) {
	tests := []struct {
		name         string
		length, w, b int
		played, want bool
	}{
		{name: "money", length: 0, want: false},
		{name: "opening 7", length: 7, want: false},
		{name: "opening 1", length: 1, want: true},
		{name: "first to 6 in a 7", length: 7, w: 6, b: 4, want: true},
		{name: "2-0 in a 3", length: 3, w: 2, want: true},
		{name: "2-1 in a 5 is not yet", length: 5, w: 2, b: 1, want: false},
		{name: "6-6 after crawford was played", length: 7, w: 6, b: 6, played: true, want: false},
		{name: "match already over", length: 7, w: 7, b: 4, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CrawfordNow(tc.length, tc.w, tc.b, tc.played); got != tc.want {
				t.Fatalf("crawford %v, want %v", got, tc.want)
			}
		})
	}
}
