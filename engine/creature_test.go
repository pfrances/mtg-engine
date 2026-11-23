package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule302_1_CreatureSpellResolvesOntoTheBattlefield checks 302.1, 608.3a: a creature card is cast at sorcery speed and becomes a permanent as it resolves.
func TestRule302_1_CreatureSpellResolvesOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustCastWithFloatingMana(t, g, 0, "Grizzly Bears", engine.ColorGreen, engine.ColorBlue)

	passAll(g)

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) names = %v, want %v", got, want)
	}
}
