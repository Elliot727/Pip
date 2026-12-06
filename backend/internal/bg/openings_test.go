package bg

import "testing"

func TestMoneyOpenings(t *testing.T) {
	if len(MoneyOpenings) != 15 {
		t.Fatalf("len %d, want 15", len(MoneyOpenings))
	}
	seen := map[[2]int]bool{}
	for i, lesson := range MoneyOpenings {
		if lesson.D1 <= lesson.D2 || lesson.D1 > 6 || lesson.D2 < 1 {
			t.Fatalf("entry %d dice %d-%d, want high die first in 2–6 / 1–5", i, lesson.D1, lesson.D2)
		}
		key := [2]int{lesson.D1, lesson.D2}
		if seen[key] {
			t.Fatalf("duplicate %d-%d", lesson.D1, lesson.D2)
		}
		seen[key] = true
		if len(lesson.Preferred) == 0 || lesson.Note == "" {
			t.Fatalf("entry %d missing preferred or note", i)
		}
	}
}

func TestLookupOpening(t *testing.T) {
	lesson, idx, ok := LookupOpening(1, 3)
	if !ok || idx != 1 || lesson.D1 != 3 || lesson.D2 != 1 {
		t.Fatalf("1-3 → %+v idx %d ok %v", lesson, idx, ok)
	}
	if len(lesson.Preferred) != 2 || lesson.Preferred[0] != p(8, 5) || lesson.Preferred[1] != p(6, 5) {
		t.Fatalf("3-1 preferred %+v", lesson.Preferred)
	}
	if _, _, ok := LookupOpening(6, 6); ok {
		t.Fatal("doubles should miss the book")
	}
}

func TestOpeningByIndex(t *testing.T) {
	lesson, ok := OpeningByIndex(0)
	if !ok || lesson.D1 != 2 || lesson.D2 != 1 {
		t.Fatalf("index 0 %+v ok %v", lesson, ok)
	}
	if _, ok := OpeningByIndex(-1); ok {
		t.Fatal("index -1")
	}
	if _, ok := OpeningByIndex(len(MoneyOpenings)); ok {
		t.Fatal("index past end")
	}
}
