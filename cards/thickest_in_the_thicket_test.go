package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThickestInTheThicketPutsCountersEqualToPowerOnTheTarget checks "put X +1/+1 counters on target creature, where X is that creature's power.".
func TestThickestInTheThicketPutsCountersEqualToPowerOnTheTarget(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Thickest in the Thicket"}, with(forests(5), "Hill Giant")...))

	mustCastFromHandAndResolve(t, g)

	if got := powerToughness(t, g, "Hill Giant"); got != [2]int{6, 6} {
		t.Errorf("Hill Giant = %v, want 6/6", got)
	}
}

// TestThickestInTheThicketDrawsTwoWithTheGreatestPower checks "if you control the creature with the greatest power or tied for the greatest power.".
func TestThickestInTheThicketDrawsTwoWithTheGreatestPower(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		opponent string
		want     int
	}{
		"tied":    {"Hill Giant", 2},
		"smaller": {"Gigantosaurus", 0},
	} {
		s := mainPhase(nil, with(opponents(c.opponent), "Thickest in the Thicket", "Hill Giant")...)
		g := mustGameAt(t, s)
		mustPassTo(t, g, 3, model.StepEnd)
		mustResolveStack(t, g)

		if got := handSize(g); got != c.want {
			t.Errorf("%s: hand = %d cards, want %d", name, got, c.want)
		}
	}
}

// TestThickestInTheThicketComparesNegativePowers checks that -1 is less than 0 (107.1b): your Giant Spider, -1/1, isn't the greatest beside an opponent's 0/2.
func TestThickestInTheThicketComparesNegativePowers(t *testing.T) {
	t.Parallel()

	shrunk := func(p model.PlayerID, counters int) engine.Permanent {
		return engine.Permanent{Card: "Giant Spider", Owner: p, EnteredUnder: p, Counters: model.CountersOf(model.CounterKindMinusOneMinusOne, counters)}
	}
	g := mustGameAt(t, mainPhase(nil, with([]engine.Permanent{shrunk(0, 3), shrunk(1, 2)}, "Thickest in the Thicket")...))

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
