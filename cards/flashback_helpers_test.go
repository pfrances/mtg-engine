package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// mustCastWithFlashback has player 0 cast the card of that name in their graveyard with flashback and those choices, and everyone pass until the stack is empty.
func mustCastWithFlashback(t *testing.T, g *engine.Game, name string, choices engine.CastChoices) {
	t.Helper()

	i := slices.IndexFunc(g.Graveyard(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == name })
	if i < 0 {
		t.Fatalf("Graveyard(0) = %q, want %s in it", names(g, g.Graveyard(0)), name)
	}
	choices.Way = spellcast.Way{AlternativeCost: model.AlternativeCostKindFlashback}
	if err := g.CastSpell(0, g.Graveyard(0)[i], choices); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", name, err)
	}
	mustResolveStack(t, g)
}
