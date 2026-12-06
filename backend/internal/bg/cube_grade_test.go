package bg

import "testing"

const (
	// White on roll, one checker vs a closed board: a money cash.
	cashWhiteXGID = "XGID=-A----------------------n-:0:0:1:00:0:0:0:0:10"
	// Black on roll in the same race.
	cashBlackXGID = "XGID=-------------N----------a-:0:0:-1:00:0:0:0:0:10"
)

func TestGradeCubeOfferOpeningIsNoDouble(t *testing.T) {
	b := NewStartingBoard()
	b.Turn = White
	stay := GradeCubeOffer(&b, false)
	if stay.Best != CubePlayedNoDouble || stay.Played != CubePlayedNoDouble || stay.Rank != 1 {
		t.Fatalf("opening roll: %+v", stay)
	}
	if GradeLabel(stay.EquityLoss) != "top" {
		t.Fatalf("opening no-double grade %s loss %v", GradeLabel(stay.EquityLoss), stay.EquityLoss)
	}
	offer := GradeCubeOffer(&b, true)
	if offer.Played != CubePlayedDouble || offer.Best != CubePlayedNoDouble || offer.Rank != 2 {
		t.Fatalf("opening double: %+v", offer)
	}
	if offer.EquityLoss <= 0 {
		t.Fatalf("doubling the opening should cost equity, loss %v", offer.EquityLoss)
	}
}

func TestGradeCubeOfferCashIsDouble(t *testing.T) {
	b, err := ParseXGID(cashWhiteXGID)
	if err != nil {
		t.Fatal(err)
	}
	if got := EvaluateCube(&b); got.Action != ActionDoublePass {
		t.Fatalf("fixture action %s, want %s", got.Action, ActionDoublePass)
	}
	cash := GradeCubeOffer(&b, true)
	if cash.Played != CubePlayedDouble || cash.Best != CubePlayedDouble || cash.Rank != 1 {
		t.Fatalf("cash double: %+v", cash)
	}
	if GradeLabel(cash.EquityLoss) != "top" {
		t.Fatalf("cash double grade %s loss %v", GradeLabel(cash.EquityLoss), cash.EquityLoss)
	}
	roll := GradeCubeOffer(&b, false)
	if roll.Played != CubePlayedNoDouble || roll.Best != CubePlayedDouble || roll.Rank != 2 {
		t.Fatalf("cash no-double: %+v", roll)
	}
}

func TestGradeCubeOfferMissedDoubleTake(t *testing.T) {
	// Woolsey: post-Crawford 2-away/1-away, trailer doubles, leader takes.
	b, err := ParseXGID("XGID=-b----E-C---dE---c-e----B-:0:0:1:00:1:2:0:3:10")
	if err != nil {
		t.Fatal(err)
	}
	if got := EvaluateCube(&b); got.Action != ActionDoubleTake {
		t.Fatalf("fixture action %s, want %s", got.Action, ActionDoubleTake)
	}
	missed := GradeCubeOffer(&b, false)
	if missed.Played != CubePlayedNoDouble || missed.Best != CubePlayedDouble || missed.Rank != 2 {
		t.Fatalf("missed double: %+v", missed)
	}
	if missed.EquityLoss <= 0 {
		t.Fatalf("rolling a double-take should cost match equity, loss %v", missed.EquityLoss)
	}
	took := GradeCubeOffer(&b, true)
	if took.Rank != 1 || GradeLabel(took.EquityLoss) != "top" {
		t.Fatalf("correct double: %+v", took)
	}
}

func TestGradeCubeResponseCashIsDrop(t *testing.T) {
	b, err := ParseXGID(cashWhiteXGID)
	if err != nil {
		t.Fatal(err)
	}
	drop := GradeCubeResponse(&b, false)
	if drop.Played != CubePlayedDrop || drop.Best != CubePlayedDrop || drop.Rank != 1 {
		t.Fatalf("cash drop: %+v", drop)
	}
	if GradeLabel(drop.EquityLoss) != "top" {
		t.Fatalf("cash drop grade %s loss %v", GradeLabel(drop.EquityLoss), drop.EquityLoss)
	}
	take := GradeCubeResponse(&b, true)
	if take.Played != CubePlayedTake || take.Best != CubePlayedDrop || take.Rank != 2 {
		t.Fatalf("cash take: %+v", take)
	}
	if take.EquityLoss <= 0 {
		t.Fatalf("taking a cash should cost equity, loss %v", take.EquityLoss)
	}
}

func TestGradeCubeResponseUsesTakerSeat(t *testing.T) {
	b, err := ParseXGID(cashBlackXGID)
	if err != nil {
		t.Fatal(err)
	}
	drop := GradeCubeResponse(&b, false)
	if drop.Best != CubePlayedDrop || drop.Rank != 1 {
		t.Fatalf("black cash drop: %+v", drop)
	}
}
