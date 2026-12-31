package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestAbominationDiscardedThisTurnIsCastWithMayhem checks "Menace, trample" and "Mayhem {4}{R}".
func TestAbominationDiscardedThisTurnIsCastWithMayhem(t *testing.T) {
	t.Parallel()

	const abomination = "Abomination, World Ravager"
	s := mainPhase([]string{"Careful Study", abomination}, append(lands("Mountain", 5), lands("Island", 1)...)...)
	g := mustGameAt(t, s)

	mustCast(t, g, "Careful Study")
	mustResolveStack(t, g)
	i := slices.IndexFunc(g.Graveyard(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == abomination })
	if i < 0 {
		t.Fatalf("Graveyard(0) = %q, want Abomination discarded", names(g, g.Graveyard(0)))
	}
	if err := g.CastSpell(0, g.Graveyard(0)[i], engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMayhem}}); err != nil {
		t.Fatalf("CastSpell(0, Abomination) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	got := mustPermanentNamed(t, g, 0, abomination)
	if !got.Keywords.Has(model.KeywordMenace) || !got.Keywords.Has(model.KeywordTrample) {
		t.Errorf("keywords = %v, want menace and trample", got.Keywords)
	}
}
