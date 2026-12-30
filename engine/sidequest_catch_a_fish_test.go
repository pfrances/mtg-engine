package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestSidequestCatchAFishPutsAnArtifactOrCreatureIntoItsControllersHandAndTransforms checks Sidequest: Catch a Fish's "At the beginning of your upkeep, look at the top card of your library.
// If it's an artifact or creature card, you may reveal it and put it into your hand. If you put a card into your hand this way, create a Food token and transform this enchantment.":
// Grizzly Bears goes into its controller's hand if they choose to, with a Food token and Cooking Campsite, the land on its back face (701.27a); a Forest, or Grizzly Bears they keep on top, stays there.
func TestSidequestCatchAFishPutsAnArtifactOrCreatureIntoItsControllersHandAndTransforms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, top string
		put       bool // whether its controller chooses to put the card into their hand, if asked
		caught    bool
	}{
		{name: "a_creature_card_put_into_the_hand", top: "Grizzly Bears", put: true, caught: true},
		{name: "a_creature_card_its_controller_leaves", top: "Grizzly Bears"},
		{name: "a_land_card", top: "Forest", put: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionPutIntoHand {
					return nil
				}
				if tc.put {
					return []int{0}
				}
				return []int{}
			}})
			engine.PutOntoBattlefield(g, 0, "Sidequest: Catch a Fish")
			mustPassUntil(t, g, 1+g.PlayerCount(), model.StepUpkeep) // player 0's next upkeep, the trigger on the stack
			engine.PutOnTopOfLibrary(g, 0, tc.top)
			mustResolveStack(t, g)

			if got := slices.Contains(names(g, g.Hand(0)), tc.top); got != tc.caught {
				t.Errorf("%s in Hand(0) = %t, want %t", tc.top, got, tc.caught)
			}
			want := []string{"Sidequest: Catch a Fish"}
			if tc.caught {
				want = []string{"Cooking Campsite", "Food Token"}
			}
			got := slices.Sorted(slices.Values(permanentNames(g, 0)))
			if !slices.Equal(got, want) {
				t.Errorf("player 0's permanents = %v, want %v", got, want)
			}
		})
	}
}
