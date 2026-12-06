package bg

// OpeningLesson is one money-play opening from the 15-roll book.
type OpeningLesson struct {
	D1, D2       int
	Preferred    []Play
	Alternatives [][]Play
	Note         string
}

func p(from, to int8) Play { return Play{From: from, To: to} }

// MoneyOpenings is the curated 15 non-double money-play book, high die first.
var MoneyOpenings = []OpeningLesson{
	{2, 1, []Play{p(13, 11), p(6, 5)}, [][]Play{{p(24, 23), p(13, 11)}}, "Splits a back checker and brings a builder down. The slotting play is the more ambitious alternative."},
	{3, 1, []Play{p(8, 5), p(6, 5)}, nil, "Makes the 5-point, the most valuable point in your inner board."},
	{3, 2, []Play{p(24, 21), p(13, 11)}, nil, "Splits the back checkers and develops a builder from the midpoint."},
	{4, 1, []Play{p(24, 23), p(13, 9)}, [][]Play{{p(13, 9), p(6, 5)}}, "Splits safely while bringing down a useful builder. Slotting the 5-point is the aggressive alternative."},
	{4, 2, []Play{p(8, 4), p(6, 4)}, nil, "Makes the 4-point and strengthens your home board immediately."},
	{4, 3, []Play{p(24, 21), p(13, 9)}, nil, "Combines a back-checker split with development from the midpoint."},
	{5, 1, []Play{p(24, 23), p(13, 8)}, nil, "Splits a back checker and adds another checker to the useful 8-point."},
	{5, 2, []Play{p(13, 8), p(13, 11)}, [][]Play{{p(24, 22), p(13, 8)}}, "Brings two builders down efficiently; splitting with the 2 is also a sound strategic choice."},
	{5, 3, []Play{p(8, 3), p(6, 3)}, nil, "Makes the 3-point, giving you a second home-board point."},
	{5, 4, []Play{p(24, 20), p(13, 8)}, nil, "Splits to the opponent’s 5-point and develops a checker to the 8-point."},
	{6, 1, []Play{p(13, 7), p(8, 7)}, nil, "Makes the bar point, extending your prime and controlling a key landing point."},
	{6, 2, []Play{p(24, 18), p(13, 11)}, nil, "Runs one back checker to safety while developing a builder."},
	{6, 3, []Play{p(24, 18), p(13, 10)}, nil, "Runs one back checker and brings a checker into the outer board."},
	{6, 4, []Play{p(24, 18), p(13, 9)}, nil, "Runs a back checker and develops a builder from the midpoint."},
	{6, 5, []Play{p(24, 18), p(18, 13)}, nil, "Uses both dice to run one back checker all the way to the midpoint."},
}

func sortedOpeningDice(d1, d2 int) (int, int) {
	if d1 >= d2 {
		return d1, d2
	}
	return d2, d1
}

// LookupOpening finds a non-double money-play lesson. Dice order does not matter.
func LookupOpening(d1, d2 int) (OpeningLesson, int, bool) {
	hi, lo := sortedOpeningDice(d1, d2)
	for i, lesson := range MoneyOpenings {
		if lesson.D1 == hi && lesson.D2 == lo {
			return lesson, i, true
		}
	}
	return OpeningLesson{}, -1, false
}

// OpeningByIndex returns the lesson at i (0-based) in MoneyOpenings.
func OpeningByIndex(i int) (OpeningLesson, bool) {
	if i < 0 || i >= len(MoneyOpenings) {
		return OpeningLesson{}, false
	}
	return MoneyOpenings[i], true
}
