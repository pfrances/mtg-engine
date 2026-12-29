package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestParadiseDruidHasHexproofAsLongAsItsUntapped checks "This creature has hexproof as long as it's untapped.".
func TestParadiseDruidHasHexproofAsLongAsItsUntapped(t *testing.T) {
	t.Parallel()

	for tapped, targetable := range map[bool]bool{false: false, true: true} {
		g := mustGameAt(t, spellStart("Swords to Plowshares", []string{"Plains"}, engine.Permanent{Card: "Paradise Druid", Owner: 1, EnteredUnder: 1, Tapped: tapped}))

		if got := slices.Contains(targetNames(g, g.Hand(0)[0]), "Paradise Druid"); got != targetable {
			t.Errorf("an opponent can target Paradise Druid tapped=%v: %v, want %v", tapped, got, targetable)
		}
	}
}

// TestParadiseDruidAddsOneManaOfAnyColor checks "{T}: Add one mana of any color.".
func TestParadiseDruidAddsOneManaOfAnyColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}, Battlefield: permanentsNamed("Paradise Druid")})

	mustTapForColor(t, g, g.Permanents(0)[0], 1, model.ColorBlue)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 1 {
		t.Errorf("blue mana in player 0's pool = %d, want 1", got)
	}
}

// mustTapForColor has player 0 tap the permanent for the mana ability of the index, choosing the color.
func mustTapForColor(t *testing.T, g *engine.Game, id model.ObjectID, ability int, color model.Color) {
	t.Helper()

	if err := g.TapForMana(0, id, engine.ManaChoice{Ability: ability, Color: color}); err != nil {
		t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", mustObject(t, g, id).Name, err)
	}
}
