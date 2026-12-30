package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestManaGeyserAddsRedForEachTappedLandOfTheOpponents checks "Add {R} for each tapped land your opponents control.":
// no untapped land of theirs, no tapped nonland and no tapped land of its caster counts.
func TestManaGeyserAddsRedForEachTappedLandOfTheOpponents(t *testing.T) {
	t.Parallel()

	theirLands := []engine.Permanent{
		{Card: "Island", Owner: 1, EnteredUnder: 1, Tapped: true}, {Card: "Forest", Owner: 1, EnteredUnder: 1, Tapped: true},
		{Card: "Island", Owner: 1, EnteredUnder: 1}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1, Tapped: true},
		{Card: "Mountain", Tapped: true},
	}
	g := mustGameAt(t, spellStart("Mana Geyser", []string{"Mountain", "Mountain", "Mountain", "Mountain", "Mountain"}, theirLands...))

	mustCastAndResolve(t, g, "Mana Geyser")

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorRed]; got != 2 {
		t.Errorf("Player(0).ManaPool[Red] = %d, want 2", got)
	}
}
