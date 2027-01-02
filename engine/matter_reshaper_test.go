package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestMatterReshaperPutsTheTopCardOntoTheBattlefieldOrIntoItsControllersHand checks Matter Reshaper's "When this creature dies, reveal the top card of your library. You may put that card
// onto the battlefield if it's a permanent card with mana value 3 or less. Otherwise, put that card into your hand.": Sol Ring goes onto the battlefield if its controller chooses to,
// and into their hand if they don't; Hill Giant, of mana value 4, goes into their hand.
func TestMatterReshaperPutsTheTopCardOntoTheBattlefieldOrIntoItsControllersHand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, top   string
		put         bool // whether its controller chooses to put the card onto the battlefield, if asked
		battlefield bool
	}{
		{name: "a_permanent_card_put_onto_the_battlefield", top: "Sol Ring", put: true, battlefield: true},
		{name: "a_permanent_card_its_controller_keeps", top: "Sol Ring"},
		{name: "a_permanent_card_of_mana_value_4", top: "Hill Giant", put: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionPutOntoBattlefield {
					return nil
				}
				if tc.put {
					return []int{0}
				}
				return []int{}
			}})
			reshaper := engine.PutOntoBattlefield(g, 0, "Matter Reshaper")
			engine.PutOnTopOfLibrary(g, 0, tc.top)
			engine.PutCounters(g, reshaper, model.CounterKindMinusOneMinusOne, 2)
			mustPass(t, g, 0) // state-based actions: it dies (704.5f)
			mustResolveStack(t, g)

			if got := slices.Contains(permanentNames(g, 0), tc.top); got != tc.battlefield {
				t.Errorf("%s on player 0's battlefield = %t, want %t", tc.top, got, tc.battlefield)
			}
			if got := slices.Contains(names(g, g.Hand(0)), tc.top); got == tc.battlefield {
				t.Errorf("%s in Hand(0) = %t, want %t", tc.top, got, !tc.battlefield)
			}
		})
	}
}
