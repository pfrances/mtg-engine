package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWindfallHasEachPlayerDrawTheGreatestNumberOfCardsAPlayerDiscarded checks "Each player discards their hand, then draws cards equal to the greatest number of cards a player
// discarded this way.": player 0 discards one card and player 1 three, so each draws three.
func TestWindfallHasEachPlayerDrawTheGreatestNumberOfCardsAPlayerDiscarded(t *testing.T) {
	t.Parallel()

	island := engine.Permanent{Card: "Island"}
	library := []string{"Forest", "Forest", "Forest", "Forest"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Windfall", "Plains"}, Library: engine.NewLibrary(library...)},
			{Life: 20, Hand: []string{"Swamp", "Swamp", "Mountain"}, Library: engine.NewLibrary(library...)},
		},
		Battlefield: []engine.Permanent{island, island, island},
	})

	mustCastFromHandAndResolve(t, g)

	for p, want := range [][]string{{"Plains", "Windfall"}, {"Mountain", "Swamp", "Swamp"}} {
		player := model.PlayerID(p)
		if got := len(g.Hand(player)); got != 3 {
			t.Errorf("Hand(%d) holds %d cards, want 3", p, got)
		}
		graveyard := names(g, g.Graveyard(player))
		slices.Sort(graveyard)
		if !slices.Equal(graveyard, want) {
			t.Errorf("Graveyard(%d) = %q, want %q", p, graveyard, want)
		}
	}
}
