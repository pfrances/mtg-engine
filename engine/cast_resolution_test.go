package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

const (
	bloodbraid = "Bloodbraid Elf"
	lightUp    = "Light Up the Stage"
)

// cascadeFrom has player 0 cast Bloodbraid Elf, whose controller's library holds the cards, the last one given on top, and resolves its cascade trigger.
// The players choose as the chooser does, nil being DefaultChooser.
func cascadeFrom(t *testing.T, chooser engine.Chooser, library ...string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	engine.PutOnTopOfLibrary(g, 0, library...)
	mustCastWith(t, g, 0, bloodbraid, engine.CastChoices{}, engine.ColorRed, engine.ColorGreen, engine.ColorColorless, engine.ColorColorless)
	passAll(g) // the cascade trigger is put on the stack above Bloodbraid Elf as player 0 receives priority, and everyone passes it
	return g
}

// TestRule608_2g_CascadeCastsTheSpellAboveTheResolvingOne checks 608.2g, 117.1a, 702.85a: cascade has player 0 cast Light Up the Stage, a sorcery, as it resolves,
// with the stack not empty: no timing restriction applies, the spell goes on the stack above Bloodbraid Elf, and the cascade ability resolves in full.
func TestRule608_2g_CascadeCastsTheSpellAboveTheResolvingOne(t *testing.T) {
	t.Parallel()

	g := cascadeFrom(t, nil, lightUp, "Forest", "Island")
	if got := names(g, g.Stack()); !slices.Equal(got, []string{bloodbraid, lightUp}) {
		t.Errorf("Stack() = %q, want Light Up the Stage above Bloodbraid Elf", got)
	}
	if p, ok := g.PriorityPlayer(); !ok || p != 0 {
		t.Errorf("PriorityPlayer() = %d, %t, want player 0, who receives priority once the cascade has resolved", p, ok)
	}
}
