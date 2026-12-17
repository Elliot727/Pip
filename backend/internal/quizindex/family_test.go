package quizindex

import (
	"testing"

	"github.com/Elliot727/pip-backend/internal/bg"
)

func TestClassifyFamily(t *testing.T) {
	cases := []struct {
		name string
		xgid string
		want string
	}{
		{
			name: "race two-sided bear-off",
			xgid: "XGID=----EEE------------eee----:0:0:1:65:0:0:1:0:10",
			want: "race",
		},
		{
			name: "race split home boards",
			xgid: "XGID=-CCCCC--------------ccccc-:0:0:1:31:0:0:1:0:10",
			want: "race",
		},
		{
			name: "backgame 24 and 23 trail 40",
			xgid: "XGID=------C-C----C-----eee-CC-:0:0:1:42:0:0:1:0:10",
			want: "backgame",
		},
		{
			name: "backgame 21 and 20 trail 40",
			xgid: "XGID=-------------K----ghBB----:0:0:1:53:0:0:1:0:10",
			want: "backgame",
		},
		{
			name: "holding 20-point trail",
			xgid: "XGID=-------------M-----oB-----:0:0:1:61:0:0:1:0:10",
			want: "holding",
		},
		{
			name: "holding bar-point trail",
			xgid: "XGID=------------hM----Bg------:0:0:1:43:0:0:1:0:10",
			want: "holding",
		},
		{
			name: "prime white 8-4 traps black on 1",
			xgid: "XGID=-b--BBBBB----E-----m------:0:0:1:32:0:0:1:0:10",
			want: "prime",
		},
		{
			name: "prime black 17-21 traps white on 24",
			xgid: "XGID=------M-----e----bbbbb--B-:0:0:1:52:0:0:1:0:10",
			want: "prime",
		},
		{
			name: "blitz two on the bar",
			xgid: "XGID=b-B-B-B-C---mF------------:0:0:1:64:0:0:1:0:10",
			want: "blitz",
		},
		{
			name: "blitz four home points and a blot",
			xgid: "XGID=--BBaBB-G----------n------:0:0:1:41:0:0:1:0:10",
			want: "blitz",
		},
		{
			name: "opening starting 31",
			xgid: "XGID=-b----E-C---eE---c-e----B-:0:0:1:31:0:0:1:0:10",
			want: "opening",
		},
		{
			name: "opening after 65 24/13",
			xgid: "XGID=-b----E-C---eF---c-e----A-:0:0:1:42:0:0:1:0:10",
			want: "opening",
		},
		{
			name: "prime three-point traps black on 1",
			xgid: "XGID=-b-BB-BBB---cC---cbe----B-:0:0:1:54:0:0:1:0:10",
			want: "prime",
		},
		{
			name: "unclear 2-prime",
			xgid: "XGID=-b--B--BB--EeB---c-e----B-:0:0:1:54:0:0:1:0:10",
			want: "",
		},
		{
			name: "race late running game",
			xgid: "XGID=--FH-----aA-----------hf--:0:0:1:32:0:0:1:0:10",
			want: "race",
		},
		{
			name: "unclear ace-point not a holding anchor",
			xgid: "XGID=-------------M-----o----B-:0:0:1:21:0:0:1:0:10",
			want: "",
		},
		{
			name: "unclear 20-point does not trail",
			xgid: "XGID=-b----M-----e----c-eB-----:0:0:1:62:0:0:1:0:10",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			board, err := bg.DecodeXGID(tc.xgid)
			if err != nil {
				t.Fatal(err)
			}
			if got := ClassifyFamily(board); got != tc.want {
				t.Fatalf("ClassifyFamily=%q want %q\n%s\npips %d/%d contact %v",
					got, tc.want, tc.xgid, board.PipCount(bg.White), board.PipCount(bg.Black),
					bg.HasContact(&board))
			}
		})
	}
}

func TestClassifyFamilyBlackToMove(t *testing.T) {
	holding := encodeFamilyBoard(t, map[int]int8{
		5: -2, 12: -13,
		6: 15,
	}, 0, 0, bg.Black, 3, 1)
	board, err := bg.DecodeXGID(holding)
	if err != nil {
		t.Fatal(err)
	}
	if board.Turn != bg.Black {
		t.Fatalf("turn %s, want black", board.Turn)
	}
	if got := ClassifyFamily(board); got != "holding" {
		t.Fatalf("black holding %q, want holding (%s)", got, holding)
	}

	back := encodeFamilyBoard(t, map[int]int8{
		6: 5, 5: 5, 4: 5,
		1: -3, 2: -3, 12: -3, 17: -3, 19: -3,
	}, 0, 0, bg.Black, 4, 2)
	board, err = bg.DecodeXGID(back)
	if err != nil {
		t.Fatal(err)
	}
	if got := ClassifyFamily(board); got != "backgame" {
		t.Fatalf("black backgame %q, want backgame (%s)", got, back)
	}
}

func encodeFamilyBoard(t *testing.T, points map[int]int8, barW, barB int8, turn bg.Color, d1, d2 int) string {
	t.Helper()
	var b bg.Board
	b.CubeValue = 1
	b.CubeOwner = bg.CubeCentre
	b.Rules = bg.RuleJacoby
	for p, n := range points {
		b.Points[p] = n
	}
	b.BarWhite = barW
	b.BarBlack = barB
	b.Turn = turn
	b.SetDice(int8(d1), int8(d2))
	if n := b.Count(bg.White); n != 15 {
		t.Fatalf("white checkers %d, want 15", n)
	}
	if n := b.Count(bg.Black); n != 15 {
		t.Fatalf("black checkers %d, want 15", n)
	}
	return bg.EncodeXGID(&b)
}
