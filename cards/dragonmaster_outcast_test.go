package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDragonmasterOutcastCreatesADragonAtYourUpkeepWithSixLands checks "At the beginning of your upkeep, if you control six or more lands, create a 5/5 red
// Dragon creature token with flying.": not with five, not with an opponent's lands, not on their upkeep.
func TestDragonmasterOutcastCreatesADragonAtYourUpkeepWithSixLands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		active        model.PlayerID
		yours, theirs int
		tokens        int
	}{
		{name: "six_lands", yours: 6, tokens: 1},
		{name: "five_lands_and_an_opponents", yours: 5, theirs: 1},
		{name: "an_opponents_upkeep", active: 1, yours: 6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", tc.yours), engine.Permanent{Card: "Dragonmaster Outcast"})
			for range tc.theirs {
				permanents = append(permanents, opponents("Mountain")...)
			}
			s := mainPhase(nil, permanents...)
			s.Step, s.Active = model.StepUpkeep, tc.active
			g := mustGameAt(t, s)

			mustResolveStack(t, g)

			if got := permanentsCount(g, "Dragon Token"); got != tc.tokens {
				t.Errorf("%d Dragon tokens, want %d", got, tc.tokens)
			}
		})
	}
}
