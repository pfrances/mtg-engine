package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const treasureName = "Treasure Token"

// TestRule111_10a_ATreasureIsTappedAndSacrificedForOneManaOfAnyColor checks 111.10a, 605.1a, 106.1a: a Treasure token is a colorless artifact, and tapping it and
// sacrificing it, which is the cost, adds one mana of the color its controller chooses.
func TestRule111_10a_ATreasureIsTappedAndSacrificedForOneManaOfAnyColor(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t, model.TreasureToken())
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)
	if o := engine.ObjectAsSeen(g, treasure); !o.Token || o.Types != model.NewTypeSet(model.CardTypeArtifact) || !o.Subtypes.Has("Treasure") || o.Colors != 0 {
		t.Fatalf("Treasure = %+v, want a colorless artifact Treasure token", o)
	}

	if err := g.TapForMana(0, treasure, engine.ManaChoice{Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, Treasure, red) returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, model.ColorRed); got != 1 {
		t.Errorf("red mana in player 0's pool = %d, want 1", got)
	}
	if got := permanentNames(g, 0); slices.Contains(got, treasureName) {
		t.Errorf("Permanents(0) = %q, want the Treasure sacrificed as the cost", got)
	}
}
