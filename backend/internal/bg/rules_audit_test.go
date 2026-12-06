package bg

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// Rules-audit coverage for legal move generation.
// Expectations follow standard backgammon (must enter, must use both dice,
// larger-die rule, maximum doubles, bear-off), not merely the current output.

func TestBarEntryRules(t *testing.T) {
	t.Run("must_enter_before_any_other_move", func(t *testing.T) {
		b := Board{BarWhite: 1, OffWhite: 12}
		b.Points[13] = 2
		b.Turn = White
		b.SetDice(6, 1)
		moves := b.LegalMoves()
		if len(moves) == 0 {
			t.Fatal("expected entries")
		}
		for _, m := range moves {
			if len(m.Plays) != 2 || m.Plays[0].From != 0 {
				t.Fatalf("move must enter first and use both dice, got %s", keyPlays(m.Plays))
			}
			if m.Plays[0].To != 19 && m.Plays[0].To != 24 {
				t.Fatalf("white die enters on 19 or 24, got %s", keyPlays(m.Plays))
			}
		}
	})

	t.Run("blocked_entry_points", func(t *testing.T) {
		// Dice 2 and 1 enter on 23 and 24. Both closed → pass, even though
		// a board checker could otherwise move.
		closed := Board{BarWhite: 1, OffWhite: 12}
		closed.Points[13] = 2
		closed.Points[24] = -2
		closed.Points[23] = -2
		closed.Turn = White
		closed.SetDice(2, 1)
		assertExactMoves(t, closed, "pass")

		// Die 1's point is closed; die 3 is open. Enter with 3, then play 1.
		// The closed point is never a destination.
		one := Board{BarWhite: 1, OffWhite: 14}
		one.Points[24] = -2
		one.Turn = White
		one.SetDice(3, 1)
		assertExactMoves(t, one, "0/22 22/21")
	})

	t.Run("one_checker_entered_then_rest_of_roll", func(t *testing.T) {
		b := Board{BarWhite: 1, OffWhite: 12}
		b.Points[13] = 2
		b.Turn = White
		b.SetDice(3, 1)
		moves := b.LegalMoves()
		requireMove(t, moves, "0/22 22/21") // same checker continues
		requireMove(t, moves, "0/22 13/12") // other checker uses the second die
		requireMove(t, moves, "0/24 24/21") // smaller die enters, larger continues
		for _, m := range moves {
			if len(m.Plays) != 2 || m.Plays[0].From != 0 {
				t.Fatalf("got %s", keyPlays(m.Plays))
			}
		}
	})

	t.Run("entry_hit_then_rest_of_roll", func(t *testing.T) {
		b := Board{BarWhite: 1, OffWhite: 14, OffBlack: 14}
		b.Points[20] = -1 // blot on the die-5 entry point
		b.Turn = White
		b.SetDice(5, 1)
		moves := b.LegalMoves()
		requireMove(t, moves, "0/20 20/19")
		nb := b.Clone()
		if err := nb.ApplyMove(Move{Plays: []Play{{From: 0, To: 20}, {From: 20, To: 19}}}); err != nil {
			t.Fatal(err)
		}
		if nb.BarWhite != 0 || nb.BarBlack != 1 || nb.Points[20] != 0 || nb.Points[19] != 1 {
			t.Fatalf("hit entry: barW=%d barB=%d p20=%d p19=%d", nb.BarWhite, nb.BarBlack, nb.Points[20], nb.Points[19])
		}
		if nb.Count(White) != 15 || nb.Count(Black) != 15 {
			t.Fatalf("counts W=%d B=%d", nb.Count(White), nb.Count(Black))
		}
	})

	t.Run("both_on_bar_doubles", func(t *testing.T) {
		b := Board{BarWhite: 2}
		b.Points[13] = 13
		b.Turn = White
		b.SetDice(6, 6)
		moves := b.LegalMoves()
		if len(moves) == 0 {
			t.Fatal("expected moves")
		}
		for _, m := range moves {
			if len(m.Plays) != 4 {
				t.Fatalf("doubles with an open entry should use 4 dice, got %s", keyPlays(m.Plays))
			}
			// Both checkers are still on the bar until each has entered,
			// so the first two plays are entries on 19 and nothing else.
			if m.Plays[0] != (Play{From: 0, To: 19}) || m.Plays[1] != (Play{From: 0, To: 19}) {
				t.Fatalf("first two plays must enter, got %s", keyPlays(m.Plays))
			}
		}

		// Entry point closed: the whole roll is lost.
		b.Points[19] = -2
		b.SetDice(6, 6)
		assertExactMoves(t, b, "pass")
	})

	t.Run("both_on_bar_non_doubles", func(t *testing.T) {
		// Both entry points open: both checkers enter, no board move.
		open := Board{BarWhite: 2, OffWhite: 13}
		open.Turn = White
		open.SetDice(6, 5)
		assertExactMoves(t, open, "0/19 0/20", "0/20 0/19")

		// Only the larger entry is open. The second checker stays on the bar,
		// so the other die cannot move the checker that just entered.
		one := Board{BarWhite: 2, OffWhite: 13}
		one.Points[20] = -2
		one.Turn = White
		one.SetDice(6, 5)
		assertExactMoves(t, one, "0/19")
	})

	t.Run("fully_closed_board_passes", func(t *testing.T) {
		b := Board{BarWhite: 1, OffWhite: 14}
		for p := 19; p <= 24; p++ {
			b.Points[p] = -2
		}
		b.Turn = White
		for _, dice := range [][2]int8{{6, 1}, {3, 3}, {5, 5}} {
			b.SetDice(dice[0], dice[1])
			assertExactMoves(t, b, "pass")
			nb := b.Clone()
			if err := nb.ApplyMove(Move{}); err != nil {
				t.Fatalf("pass apply %v: %v", dice, err)
			}
			if nb.Points != b.Points || nb.BarWhite != b.BarWhite || nb.Remaining != nil {
				t.Fatal("pass changed the position")
			}
		}
	})

	t.Run("black_entry", func(t *testing.T) {
		// Die 1 is blocked (point 1). Enter with 2, then step forward.
		b := Board{BarBlack: 1, OffBlack: 14}
		b.Points[1] = 2
		b.Turn = Black
		b.SetDice(1, 2)
		assertExactMoves(t, b, "0/2 2/3")

		// Both on the bar, doubles, open 4-point: enter twice then play the rest.
		both := Board{BarBlack: 2, OffBlack: 13}
		both.Turn = Black
		both.SetDice(4, 4)
		moves := both.LegalMoves()
		for _, m := range moves {
			if len(m.Plays) != 4 || m.Plays[0] != (Play{From: 0, To: 4}) || m.Plays[1] != (Play{From: 0, To: 4}) {
				t.Fatalf("black doubles entry: %s", keyPlays(m.Plays))
			}
		}
		// Fully closed black entry board.
		shut := Board{BarBlack: 1, OffBlack: 14}
		for p := 1; p <= 6; p++ {
			shut.Points[p] = 2
		}
		shut.Turn = Black
		shut.SetDice(6, 3)
		assertExactMoves(t, shut, "pass")
	})
}

func TestMustUseBothDice(t *testing.T) {
	t.Run("both_playable_every_move_uses_both", func(t *testing.T) {
		b := Board{OffWhite: 13, OffBlack: 15}
		b.Points[13] = 1
		b.Points[8] = 1
		b.Turn = White
		b.SetDice(4, 2)
		moves := b.LegalMoves()
		if len(moves) < 2 {
			t.Fatalf("expected several moves, got %v", moves)
		}
		for _, m := range moves {
			if len(m.Plays) != 2 {
				t.Fatalf("both dice playable, got %s", keyPlays(m.Plays))
			}
		}
	})

	t.Run("only_one_die_playable", func(t *testing.T) {
		// 6 is blocked directly (13→7) and as a continuation (11→5).
		// Only 13/11 (the 2) can be played.
		b := Board{OffWhite: 14}
		b.Points[13] = 1
		b.Points[7] = -2
		b.Points[5] = -2
		b.Turn = White
		b.SetDice(6, 2)
		assertExactMoves(t, b, "13/11")
	})

	t.Run("opening_rolls_use_every_die", func(t *testing.T) {
		for d1 := int8(1); d1 <= 6; d1++ {
			for d2 := int8(1); d2 <= 6; d2++ {
				b := NewStartingBoard()
				b.Turn = White
				b.SetDice(d1, d2)
				want := 2
				if d1 == d2 {
					want = 4
				}
				for _, m := range b.LegalMoves() {
					if len(m.Plays) != want {
						t.Fatalf("opening %d%d: got %s", d1, d2, keyPlays(m.Plays))
					}
				}
			}
		}
	})
}

func TestLargerDieRule(t *testing.T) {
	t.Run("either_die_alone_must_play_larger", func(t *testing.T) {
		// 13/7 (6) then 7/2 blocked; 13/8 (5) then 8/2 blocked.
		// Each die works alone, so the larger must be played.
		b := Board{OffWhite: 14}
		b.Points[13] = 1
		b.Points[2] = -2
		b.Turn = White
		b.SetDice(6, 5)
		assertExactMoves(t, b, "13/7")
		if err := b.ApplyMove(Move{Plays: []Play{{From: 13, To: 8}}}); err == nil {
			t.Fatal("smaller die alone was accepted")
		}
		if err := b.ApplyMove(Move{Plays: []Play{{From: 13, To: 7}}}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("only_smaller_die_playable", func(t *testing.T) {
		b := Board{OffWhite: 14}
		b.Points[13] = 1
		b.Points[7] = -2 // 13-6 blocked
		b.Points[5] = -2 // 11-6 blocked, so the 6 cannot follow the 2
		b.Turn = White
		b.SetDice(6, 2)
		assertExactMoves(t, b, "13/11")
	})

	t.Run("bar_entry_either_alone_must_play_larger", func(t *testing.T) {
		// Enter 21 (die 4) or 23 (die 2); both continuations land on closed 19.
		b := Board{BarWhite: 1, OffWhite: 14}
		b.Points[19] = -2
		b.Turn = White
		b.SetDice(4, 2)
		assertExactMoves(t, b, "0/21")
	})

	t.Run("bar_entry_only_smaller_open", func(t *testing.T) {
		b := Board{BarWhite: 1, OffWhite: 14}
		b.Points[21] = -2 // die 4 cannot enter
		b.Points[19] = -2 // 23-4 blocked
		b.Turn = White
		b.SetDice(4, 2)
		assertExactMoves(t, b, "0/23")
	})

	t.Run("overshoot_bearoff_is_not_a_pass", func(t *testing.T) {
		// Only the 6 can be used, and it bears off from a lower point.
		// dieUsed reports the point, not the die; the move must still be kept.
		b := Board{OffWhite: 14}
		b.Points[4] = 1
		b.Points[1] = -2 // blocks 4-3
		b.Turn = White
		b.SetDice(6, 3)
		if !b.canBearOff(White) {
			t.Fatal("expected bear-off")
		}
		assertExactMoves(t, b, "4/0")
	})

	t.Run("black_either_die_alone_must_play_larger", func(t *testing.T) {
		b := Board{OffBlack: 14}
		b.Points[12] = -1
		b.Points[23] = 2 // blocks 18+5 and 17+6
		b.Turn = Black
		b.SetDice(6, 5)
		assertExactMoves(t, b, "12/18")
	})
}

func TestDoublesRules(t *testing.T) {
	t.Run("play_all_four_when_open", func(t *testing.T) {
		b := Board{OffWhite: 14}
		b.Points[8] = 1
		b.Turn = White
		b.SetDice(1, 1)
		assertExactMoves(t, b, "8/7 7/6 6/5 5/4")
	})

	t.Run("partial_when_blocked", func(t *testing.T) {
		// Two of four: 8→6→4, and 4→2 is closed.
		two := Board{OffWhite: 14}
		two.Points[8] = 1
		two.Points[2] = -2
		two.Turn = White
		two.SetDice(2, 2)
		assertExactMoves(t, two, "8/6 6/4")

		// Three of four: 6→5→4→3, and 3→2 is closed. Die 1 cannot bear yet.
		three := Board{OffWhite: 14}
		three.Points[6] = 1
		three.Points[2] = -2
		three.Turn = White
		three.SetDice(1, 1)
		assertExactMoves(t, three, "6/5 5/4 4/3")

		// Two checkers left, each 6 bears one off. Only two of the four dice exist to play.
		off := Board{OffWhite: 13}
		off.Points[1] = 2
		off.Turn = White
		off.SetDice(6, 6)
		assertExactMoves(t, off, "1/0 1/0")
	})
}

func TestBearOffRules(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		b := Board{OffWhite: 13}
		b.Points[4] = 2
		b.Turn = White
		b.SetDice(4, 1)
		// Die 4 bears the exact point; it does not also bear the other checker.
		// Die 1 cannot bear while a checker sits on 4, so it steps 4→3.
		assertExactMoves(t, b, "4/0 4/3", "4/3 4/0")
		if bears, ok := bearOffs(b.partialPlays(4)); !ok || len(bears) != 1 || bears[0] != (Play{From: 4, To: 0}) {
			t.Fatalf("exact die 4 bear-offs: %v", b.partialPlays(4))
		}
	})

	t.Run("higher_die_bears_highest_occupied_only", func(t *testing.T) {
		b := Board{OffWhite: 13}
		b.Points[3] = 1
		b.Points[1] = 1
		b.Turn = White
		b.SetDice(6, 5)
		// Neither die has a checker on its exact point, and nothing is higher
		// than 3, so each die bears from 3. The 1 is borne only after that.
		assertExactMoves(t, b, "3/0 1/0")
		for _, die := range []int8{6, 5} {
			bears, _ := bearOffs(b.partialPlays(die))
			if len(bears) != 1 || bears[0].From != 3 {
				t.Fatalf("die %d bear-offs %v, want only 3/0", die, bears)
			}
		}

		blk := Board{OffBlack: 13}
		blk.Points[23] = -1
		blk.Points[24] = -1
		blk.Turn = Black
		blk.SetDice(6, 5)
		assertExactMoves(t, blk, "23/0 24/0")
	})

	t.Run("cannot_bear_lower_when_higher_occupied", func(t *testing.T) {
		// Checkers on 5 and 2. Die 4 cannot bear (4 empty, 5 is behind it).
		// A later exact bear-off is legal once a die lands on its own point:
		// 5/1 then 1/0 uses the 1 exactly, with the checker on 2 still behind.
		b := Board{OffWhite: 13}
		b.Points[5] = 1
		b.Points[2] = 1
		b.Turn = White
		b.SetDice(4, 1)
		if _, ok := bearOffs(b.partialPlays(4)); ok {
			t.Fatalf("die 4 must not bear from 2 while 5 is occupied: %v", b.partialPlays(4))
		}
		assertExactMoves(t, b, "5/1 1/0", "5/1 2/1", "5/4 4/0", "2/1 5/1")
		for _, m := range b.LegalMoves() {
			for _, p := range m.Plays {
				if p.To == 0 && p.From == 2 {
					t.Fatalf("bore the deeper checker off with the wrong die: %s", keyPlays(m.Plays))
				}
			}
		}
		// Exact point still bears when a higher checker exists.
		b.SetDice(2, 1)
		bears, ok := bearOffs(b.partialPlays(2))
		if !ok || len(bears) != 1 || bears[0] != (Play{From: 2, To: 0}) {
			t.Fatalf("die 2 should bear exactly from 2, got %v", b.partialPlays(2))
		}

		blk := Board{OffBlack: 13}
		blk.Points[20] = -1 // 5 away
		blk.Points[23] = -1 // 2 away
		blk.Turn = Black
		blk.SetDice(4, 1)
		if _, ok := bearOffs(blk.partialPlays(4)); ok {
			t.Fatalf("black die 4 must not bear past the checker on 20: %v", blk.partialPlays(4))
		}
		assertNoBearOffWhileExposed(t, blk)
	})

	t.Run("cannot_bear_with_checker_outside_home_or_on_bar", func(t *testing.T) {
		outside := Board{}
		outside.Points[8] = 1
		outside.Points[6] = 14
		outside.Turn = White
		outside.SetDice(6, 1)
		if outside.canBearOff(White) {
			t.Fatal("checker on 8")
		}
		for _, m := range outside.LegalMoves() {
			for _, p := range m.Plays {
				if p.To == 0 {
					t.Fatalf("bore off from outside home: %s", keyPlays(m.Plays))
				}
			}
		}

		onBar := Board{BarWhite: 1}
		onBar.Points[6] = 14
		onBar.Turn = White
		onBar.SetDice(6, 1)
		if onBar.canBearOff(White) {
			t.Fatal("checker on the bar")
		}
		moves := onBar.LegalMoves()
		for _, m := range moves {
			if len(m.Plays) == 0 || m.Plays[0].From != 0 {
				t.Fatalf("must enter, got %s", keyPlays(m.Plays))
			}
			for _, p := range m.Plays {
				if p.To == 0 {
					t.Fatalf("bore off while on the bar: %s", keyPlays(m.Plays))
				}
			}
		}
	})

	t.Run("hit_during_bearoff_stops_until_reentry_and_home", func(t *testing.T) {
		// White is bearing off, with a blot on 5. Black hits it from the bar.
		b := Board{OffBlack: 14, BarBlack: 1}
		b.Points[6] = 14
		b.Points[5] = 1
		b.Turn = White
		b.SetDice(6, 5)
		if !b.canBearOff(White) {
			t.Fatal("setup should bear off")
		}
		foundBear := false
		for _, m := range b.LegalMoves() {
			for _, p := range m.Plays {
				if p.To == 0 {
					foundBear = true
				}
			}
		}
		if !foundBear {
			t.Fatal("expected a bear-off before the hit")
		}

		b.Turn = Black
		b.SetDice(5, 2)
		hit := Move{Plays: []Play{{From: 0, To: 5}, {From: 5, To: 7}}}
		if err := b.ApplyMove(hit); err != nil {
			t.Fatal(err)
		}
		if b.BarWhite != 1 || b.Points[5] != 0 || b.Points[7] != -1 {
			t.Fatalf("after hit barW=%d p5=%d p7=%d", b.BarWhite, b.Points[5], b.Points[7])
		}
		if b.canBearOff(White) {
			t.Fatal("hit checker is on the bar; bearing off must stop")
		}

		b.Turn = White
		b.SetDice(4, 1)
		for _, m := range b.LegalMoves() {
			if len(m.Plays) == 0 || m.Plays[0].From != 0 {
				t.Fatalf("white must re-enter, got %s", keyPlays(m.Plays))
			}
			for _, p := range m.Plays {
				if p.To == 0 {
					t.Fatalf("bore off on the bar: %s", keyPlays(m.Plays))
				}
			}
		}
		// Re-enter. The new checker lands outside home, so bearing off stays illegal.
		if err := b.ApplyMove(Move{Plays: []Play{{From: 0, To: 21}, {From: 21, To: 20}}}); err != nil {
			t.Fatal(err)
		}
		if b.BarWhite != 0 {
			t.Fatal("expected re-entry")
		}
		if b.canBearOff(White) {
			t.Fatal("re-entry alone does not restore bearing off")
		}
		// The straggler can still reach home inside this roll. Bearing off is
		// legal only on a play that starts with every checker already home.
		b.SetDice(6, 6)
		assertNoBearOffWhileExposed(t, b)

		// Walk the straggler back into home. Bearing off resumes.
		for p := 7; p <= 24; p++ {
			if b.Points[p] > 0 {
				b.Points[6] += b.Points[p]
				b.Points[p] = 0
			}
		}
		if !b.canBearOff(White) {
			t.Fatalf("all home again:\n%s", b.String())
		}
		b.SetDice(6, 1)
		foundBear = false
		for _, m := range b.LegalMoves() {
			for _, p := range m.Plays {
				if p.To == 0 {
					foundBear = true
				}
			}
		}
		if !foundBear {
			t.Fatal("expected bear-off once every checker is home")
		}
	})
}

func TestDuplicatePlayOrdersAreNotDeduped(t *testing.T) {
	t.Run("distinct_orders_same_position_are_kept", func(t *testing.T) {
		// LegalMoves collapses identical play sequences only.
		// 24/18 then 13/8 and the reverse reach one position and both are returned.
		b := Board{OffWhite: 13, OffBlack: 15}
		b.Points[24] = 1
		b.Points[13] = 1
		b.Turn = White
		b.SetDice(6, 5)
		moves := b.LegalMoves()
		requireMove(t, moves, "24/18 13/8")
		requireMove(t, moves, "13/8 24/18")

		var got []string
		for _, seq := range []string{"24/18 13/8", "13/8 24/18"} {
			nb := b.Clone()
			if err := nb.ApplyMove(mustParseMove(t, seq)); err != nil {
				t.Fatal(err)
			}
			got = append(got, posKey(nb))
		}
		if got[0] != got[1] {
			t.Fatalf("orders diverged:\n%s\n%s", got[0], got[1])
		}
	})

	t.Run("identical_sequences_are_collapsed", func(t *testing.T) {
		// Die 6 and die 5 both bear 3 then 1, in that order. One sequence, one move.
		b := Board{OffWhite: 13}
		b.Points[3] = 1
		b.Points[1] = 1
		b.Turn = White
		b.SetDice(6, 5)
		moves := b.LegalMoves()
		if len(moves) != 1 || keyPlays(moves[0].Plays) != "3/0 1/0" {
			t.Fatalf("got %d moves %#v", len(moves), moves)
		}
	})
}

func TestXGIDRealRoundTrip(t *testing.T) {
	const opening = "-b----E-C---eE---c-e----B-"

	t.Run("starting_position", func(t *testing.T) {
		b := NewStartingBoard()
		b.Turn = White
		b.SetDice(3, 1)
		got := EncodeXGID(&b)
		want := "XGID=" + opening + ":0:0:1:31:0:0:1:0:10"
		if got != want {
			t.Fatalf("encode\n got %s\nwant %s", got, want)
		}
		// Published ids use the same position with max-cube 8 and Jacoby off.
		pub := "XGID=" + opening + ":0:0:1:31:0:0:0:0:8"
		parsed, err := ParseXGID(pub)
		if err != nil {
			t.Fatal(err)
		}
		assertSameCheckers(t, parsed, b)
		if parsed.Turn != White || parsed.Dice != [2]int8{3, 1} || len(parsed.Remaining) != 2 {
			t.Fatalf("turn/dice %+v rem %v", parsed, parsed.Remaining)
		}
		if parsed.Rules != 0 {
			t.Fatalf("published rules %d, want 0", parsed.Rules)
		}
		pubPip := "XGID=" + opening + ":0:0:1:31:0:0:0:0:10"
		if again := EncodeXGID(&parsed); again != pubPip {
			t.Fatalf("re-encode %s", again)
		}
	})

	t.Run("both_colours_to_move", func(t *testing.T) {
		for _, tc := range []struct {
			turn Color
			die  string
			fld  string
		}{
			{White, "00", "1"},
			{Black, "00", "-1"},
		} {
			b := NewStartingBoard()
			b.Turn = tc.turn
			id := "XGID=" + opening + ":0:0:" + tc.fld + ":" + tc.die + ":0:0:0:0:10"
			parsed, err := ParseXGID(strings.ToLower(id[:5]) + id[5:]) // xgid= prefix
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Turn != tc.turn || parsed.Dice != [2]int8{} {
				t.Fatalf("%s turn/dice %+v", tc.fld, parsed)
			}
			if EncodeXGID(&parsed) != "XGID="+opening+":0:0:"+tc.fld+":00:0:0:0:0:10" {
				t.Fatalf("encode %s", EncodeXGID(&parsed))
			}
		}
	})

	t.Run("bar", func(t *testing.T) {
		// One white checker hit off the 24-point: white bar is the last cell (uppercase).
		const pos = "-b----E-C---eE---c-e----AA"
		id := "XGID=" + pos + ":0:0:1:51:0:0:0:0:10"
		b, err := ParseXGID(id)
		if err != nil {
			t.Fatal(err)
		}
		if b.BarWhite != 1 || b.BarBlack != 0 || b.Points[24] != 1 || b.Points[6] != 5 || b.Points[1] != -2 {
			t.Fatalf("bar position %+v barW=%d", b.Points, b.BarWhite)
		}
		if b.Dice != [2]int8{5, 1} || b.Count(White) != 15 || b.Count(Black) != 15 {
			t.Fatalf("dice/counts %+v", b)
		}
		if EncodeXGID(&b) != id {
			t.Fatalf("encode %s", EncodeXGID(&b))
		}
	})

	t.Run("bearoff_and_doubles", func(t *testing.T) {
		// 5 white on the ace, 5 black on their ace (point 24); 10 off each. Doubles.
		const pos = "-E----------------------e-"
		if len(pos) != 26 {
			t.Fatalf("fixture length %d", len(pos))
		}
		id := "XGID=" + pos + ":0:0:-1:66:0:0:0:0:10"
		b, err := ParseXGID("  " + id + "\n")
		if err != nil {
			t.Fatal(err)
		}
		if b.Points[1] != 5 || b.Points[24] != -5 || b.OffWhite != 10 || b.OffBlack != 10 {
			t.Fatalf("points %v off %d/%d", b.Points, b.OffWhite, b.OffBlack)
		}
		if b.Turn != Black || b.Dice != [2]int8{6, 6} || len(b.Remaining) != 4 {
			t.Fatalf("turn/dice/rem %+v %v", b.Dice, b.Remaining)
		}
		if !b.canBearOff(White) || !b.canBearOff(Black) {
			t.Fatal("both sides are home")
		}
		if EncodeXGID(&b) != id {
			t.Fatalf("encode %s", EncodeXGID(&b))
		}
	})

	t.Run("published_contact_move", func(t *testing.T) {
		// gnubg-core sample. White to play 42; 8/4 6/4 is legal (black is the one on the bar).
		id := "XGID=aBaB--C-A---dE--ac-e----B-:0:0:1:42:0:0:0:0:10"
		b, err := ParseXGID(id)
		if err != nil {
			t.Fatal(err)
		}
		if b.Turn != White || b.Dice != [2]int8{4, 2} || b.BarBlack != 1 || b.BarWhite != 0 {
			t.Fatalf("header turn=%s dice=%v barW=%d barB=%d", b.Turn, b.Dice, b.BarWhite, b.BarBlack)
		}
		if b.Points[8] != 1 || b.Points[6] != 3 || b.Points[1] != 2 {
			t.Fatalf("points %+v", b.Points)
		}
		requireMove(t, b.LegalMoves(), "8/4 6/4")
		requireMove(t, b.LegalMoves(), "6/4 8/4")
		if EncodeXGID(&b) != id {
			t.Fatalf("encode %s", EncodeXGID(&b))
		}
	})
}

func TestXGIDInvalidReturnsError(t *testing.T) {
	opening := "-b----E-C---eE---c-e----B-"
	cases := []string{
		"",
		"XGID=",
		"not an xgid",
		"XGID=" + opening,                    // missing fields
		"XGID=" + opening[:25] + ":0:0:1:31", // short position
		"XGID=" + opening + "X:0:0:1:31:0:0:0:0:10", // 27 chars
		"XGID=" + "Z" + opening[1:] + ":0:0:1:31:0:0:0:0:10",
		"XGID=" + opening[:10] + "q" + opening[11:] + ":0:0:1:00:0:0:0:0:10",
		"XGID=" + strings.Repeat("O", 26) + ":0:0:1:00:0:0:0:0:10", // 16 white on every cell
		"XGID=A" + opening[1:] + ":0:0:1:00:0:0:0:0:10",            // uppercase on the black bar
		"XGID=" + opening[:25] + "a:0:0:1:00:0:0:0:0:10",           // lowercase on the white bar
		"XGID=" + opening + ":0:0:0:31:0:0:0:0:10",                 // turn 0
		"XGID=" + opening + ":0:0:2:31:0:0:0:0:10",
		"XGID=" + opening + ":0:0:x:31:0:0:0:0:10",
		"XGID=" + opening + ":0:0:1:99:0:0:0:0:10",
		"XGID=" + opening + ":0:0:1:07:0:0:0:0:10",
		"XGID=" + opening + ":0:0:1:D:0:0:0:0:10",
		"XGID=" + opening + ":0:0:1:3:0:0:0:0:10",
		"XGID=" + opening + ":0:0:1::0:0:0:0:10",
	}
	for _, id := range cases {
		t.Run(id, func(t *testing.T) {
			defer func() {
				if rec := recover(); rec != nil {
					t.Fatalf("panic: %v", rec)
				}
			}()
			if _, err := ParseXGID(id); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSeededRandomGamesInvariants(t *testing.T) {
	const games = 20
	const maxTurns = 80
	rng := rand.New(rand.NewSource(20261027))
	for g := 0; g < games; g++ {
		b := NewStartingBoard()
		if rng.Intn(2) == 0 {
			b.Turn = Black
		} else {
			b.Turn = White
		}
		for turn := 0; turn < maxTurns; turn++ {
			where := fmt.Sprintf("game %d turn %d", g, turn)
			assertCheckerInvariant(t, b, where)
			if b.Winner() != None {
				break
			}
			b.SetDice(int8(rng.Intn(6)+1), int8(rng.Intn(6)+1))
			moves := b.LegalMoves()
			if len(moves) == 0 {
				t.Fatalf("%s: no legal moves\n%s", where, b.String())
			}
			for i, m := range moves {
				nb := b.Clone()
				label := fmt.Sprintf("%s move %d %s", where, i, keyPlays(m.Plays))
				assertNoBearOffWhileExposedMove(t, nb, m, label)
				assertCheckerInvariant(t, nb, label)
			}
			chosen := moves[rng.Intn(len(moves))]
			if err := b.ApplyMove(chosen); err != nil {
				t.Fatalf("%s apply %s: %v", where, keyPlays(chosen.Plays), err)
			}
			assertCheckerInvariant(t, b, where+" after apply")
			b.Turn = b.Turn.Opp()
		}
	}
}

func assertExactMoves(t *testing.T, b Board, want ...string) {
	t.Helper()
	got := map[string]int{}
	for _, m := range b.LegalMoves() {
		got[keyPlays(m.Plays)]++
	}
	need := map[string]int{}
	for _, w := range want {
		need[w]++
	}
	if len(got) != len(need) {
		t.Fatalf("moves\n got %v\nwant %v", got, need)
	}
	for k, n := range need {
		if got[k] != n {
			t.Fatalf("move %q count %d want %d; all %v", k, got[k], n, got)
		}
	}
}

func requireMove(t *testing.T, moves []Move, seq string) {
	t.Helper()
	for _, m := range moves {
		if keyPlays(m.Plays) == seq {
			return
		}
	}
	var all []string
	for _, m := range moves {
		all = append(all, keyPlays(m.Plays))
	}
	t.Fatalf("missing %s in %v", seq, all)
}

func keyPlays(plays []Play) string {
	if len(plays) == 0 {
		return "pass"
	}
	var sb strings.Builder
	for i, p := range plays {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%d/%d", p.From, p.To)
	}
	return sb.String()
}

func mustParseMove(t *testing.T, seq string) Move {
	t.Helper()
	var plays []Play
	for _, part := range strings.Split(seq, " ") {
		var from, to int8
		if _, err := fmt.Sscanf(part, "%d/%d", &from, &to); err != nil {
			t.Fatal(err)
		}
		plays = append(plays, Play{From: from, To: to})
	}
	return Move{Plays: plays}
}

func bearOffs(plays []Play) (out []Play, any bool) {
	for _, p := range plays {
		if p.To == 0 {
			out = append(out, p)
			any = true
		}
	}
	return out, any
}

func posKey(b Board) string {
	return fmt.Sprintf("%v bar %d %d off %d %d", b.Points, b.BarWhite, b.BarBlack, b.OffWhite, b.OffBlack)
}

func assertSameCheckers(t *testing.T, got, want Board) {
	t.Helper()
	if got.Points != want.Points || got.BarWhite != want.BarWhite || got.BarBlack != want.BarBlack ||
		got.OffWhite != want.OffWhite || got.OffBlack != want.OffBlack {
		t.Fatalf("checkers\n got %s\nwant %s", posKey(got), posKey(want))
	}
}

// assertNoBearOffWhileExposed rejects a bear-off played while this side still
// has a checker on the bar or outside its home board. Reaching home earlier
// in the same roll may bear off on a later die.
func assertNoBearOffWhileExposed(t *testing.T, b Board) {
	t.Helper()
	for _, m := range b.LegalMoves() {
		nb := b.Clone()
		assertNoBearOffWhileExposedMove(t, nb, m, keyPlays(m.Plays))
	}
}

func assertNoBearOffWhileExposedMove(t *testing.T, b Board, m Move, where string) {
	t.Helper()
	for i, p := range m.Plays {
		if b.Bar(b.Turn) > 0 && p.From != 0 {
			t.Fatalf("%s play %d moves a board checker while on the bar", where, i)
		}
		if p.To == 0 && !b.canBearOff(b.Turn) {
			t.Fatalf("%s play %d bears off with a checker still outside home or on the bar\n%s", where, i, b.String())
		}
		b.applyPlay(p)
	}
}

func assertCheckerInvariant(t *testing.T, b Board, where string) {
	t.Helper()
	if b.Count(White) != 15 || b.Count(Black) != 15 {
		t.Fatalf("%s counts W=%d B=%d\n%s", where, b.Count(White), b.Count(Black), b.String())
	}
	if b.BarWhite < 0 || b.BarBlack < 0 || b.OffWhite < 0 || b.OffBlack < 0 || b.OffWhite > 15 || b.OffBlack > 15 {
		t.Fatalf("%s bar/off W %d/%d B %d/%d", where, b.BarWhite, b.OffWhite, b.BarBlack, b.OffBlack)
	}
	for p := 1; p <= 24; p++ {
		if b.Points[p] > 15 || b.Points[p] < -15 {
			t.Fatalf("%s point %d = %d", where, p, b.Points[p])
		}
	}
}
