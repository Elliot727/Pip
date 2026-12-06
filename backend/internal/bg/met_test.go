package bg

import (
	"math"
	"testing"
)

// Published Woolsey-Heinrich MWC in percent. Independent of met.go so a
// copy-paste drift fails the fixture. Source: Kit Woolsey, How to Play
// Tournament Backgammon (1993);
// https://bkgm.com/articles/Woolsey/TheMatchEquityTable/
var woolseyPublished = [15][15]int{
	{50, 70, 75, 83, 85, 90, 91, 94, 95, 97, 97, 98, 98, 99, 99},
	{30, 50, 60, 68, 75, 81, 85, 88, 91, 93, 94, 95, 96, 97, 98},
	{25, 40, 50, 59, 66, 71, 76, 80, 84, 87, 90, 92, 94, 95, 96},
	{17, 32, 41, 50, 58, 64, 70, 75, 79, 83, 86, 88, 90, 92, 93},
	{15, 25, 34, 42, 50, 57, 63, 68, 73, 77, 81, 84, 87, 89, 90},
	{10, 19, 29, 36, 43, 50, 56, 62, 67, 72, 76, 79, 82, 85, 87},
	{9, 15, 24, 30, 37, 44, 50, 56, 61, 66, 70, 74, 78, 81, 84},
	{6, 12, 20, 25, 32, 38, 44, 50, 55, 60, 65, 69, 73, 77, 80},
	{5, 9, 16, 21, 27, 33, 39, 45, 50, 55, 60, 64, 68, 72, 76},
	{3, 7, 13, 17, 23, 28, 34, 40, 45, 50, 55, 60, 64, 68, 71},
	{3, 6, 10, 14, 19, 24, 30, 35, 40, 45, 50, 55, 59, 63, 67},
	{2, 5, 8, 12, 16, 21, 26, 31, 36, 40, 45, 50, 54, 58, 62},
	{2, 4, 6, 10, 13, 18, 22, 27, 32, 36, 41, 46, 50, 54, 58},
	{1, 3, 5, 8, 11, 15, 19, 23, 28, 32, 37, 42, 46, 50, 54},
	{1, 2, 4, 7, 10, 13, 16, 20, 24, 29, 33, 38, 42, 46, 50},
}

func checkWoolsey(t *testing.T, n int) {
	t.Helper()
	for p := 1; p <= n; p++ {
		for o := 1; o <= n; o++ {
			got := int(math.Round(metPre(p, o) * 100))
			want := woolseyPublished[p-1][o-1]
			if got != want {
				t.Errorf("%d-away vs %d-away: %d, want Woolsey %d", p, o, got, want)
			}
		}
	}
}

func TestWoolsey7PointMWC(t *testing.T) {
	checkWoolsey(t, 7)
}

func TestWoolsey15PointMWC(t *testing.T) {
	checkWoolsey(t, 15)
}

func TestMETExtendsPastWoolsey(t *testing.T) {
	if math.Abs(metPre(16, 16)-0.5) > 1e-12 {
		t.Fatalf("16-away vs 16-away %v, want 1/2", metPre(16, 16))
	}
	if math.Abs(metPre(25, 25)-0.5) > 1e-12 {
		t.Fatalf("25-away vs 25-away %v, want 1/2", metPre(25, 25))
	}
	if !(metPre(1, 16) > metPre(1, 15) && metPre(1, 16) < 1) {
		t.Fatalf("Crawford 16-away leader %v, 15-away %v", metPre(1, 16), metPre(1, 15))
	}
	if !(0 < metPre(16, 1) && metPre(16, 1) < metPre(15, 1)) {
		t.Fatalf("Crawford 16-away trailer %v, 15-away %v", metPre(16, 1), metPre(15, 1))
	}
	if math.Abs(metPre(16, 3)+metPre(3, 16)-1) > 1e-9 {
		t.Fatalf("extension is not complementary: %v + %v", metPre(16, 3), metPre(3, 16))
	}
}
