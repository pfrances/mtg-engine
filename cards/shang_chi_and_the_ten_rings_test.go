package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const shangChi = "Shang-Chi and the Ten Rings"

// TestShangChiGrowsAsYouDraw checks "First strike" and "Whenever you draw a card, put a +1/+1 counter on Shang-Chi.".
func TestShangChiGrowsAsYouDraw(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Opt"}, with(lands("Island", 1), shangChi)...))

	mustCastFromHandAndResolve(t, g)

	if got := powerToughness(t, g, shangChi); got != [2]int{3, 3} {
		t.Errorf("power and toughness = %v, want [3 3]", got)
	}
	if !mustPermanentNamed(t, g, 0, shangChi).Keywords.Has(model.KeywordFirstStrike) {
		t.Error("Shang-Chi has no first strike")
	}
	if got := lifeOfEach(g)[0]; got != 20 || handSize(g) != 1 {
		t.Errorf("life = %d with %d cards in hand, want 20 with 1 before the tenth counter", got, handSize(g))
	}
}

// TestShangChiRewardsTheTenthCounter checks "When the tenth +1/+1 counter is put on Shang-Chi, you draw five cards and gain 5 life.".
func TestShangChiRewardsTheTenthCounter(t *testing.T) {
	t.Parallel()

	perms := with(lands("Island", 1), shangChi)
	perms[0].Counters = model.Counters{}.With(model.CounterKindPlusOnePlusOne, 9)
	g := mustGameAt(t, mainPhase([]string{"Opt"}, perms...))

	mustCastFromHandAndResolve(t, g)

	if got := lifeOfEach(g)[0]; got != 25 || handSize(g) != 6 {
		t.Errorf("life = %d with %d cards in hand, want 25 with 6", got, handSize(g))
	}
}

// TestShangChiIgnoresAnOpponentsDraw checks "Whenever you draw a card".
func TestShangChiIgnoresAnOpponentsDraw(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, shangChi))

	mustOpponentCastAndResolve(t, g)

	if got := powerToughness(t, g, shangChi); got != [2]int{2, 2} {
		t.Errorf("power and toughness = %v, want [2 2]", got)
	}
}
