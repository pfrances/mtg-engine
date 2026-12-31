package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestChameleonDiscardedThisTurnIsCastWithMayhemAsACopy checks "Mayhem {2}{U}" and "You may have Chameleon enter as a copy of a creature you control, except his name is
// Chameleon, Master of Disguise.": discarded to Careful Study, he is cast from the graveyard and enters as a Grizzly Bears of his name.
func TestChameleonDiscardedThisTurnIsCastWithMayhemAsACopy(t *testing.T) {
	t.Parallel()

	const chameleon = "Chameleon, Master of Disguise"
	island := engine.Permanent{Card: "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Careful Study", chameleon}, Library: engine.NewLibrary("Forest", "Forest")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{island, island, island, island, {Card: "Grizzly Bears"}},
	})

	// The default chooser discards the first cards of the hand: Chameleon and a Forest.
	mustCastFromHandAndResolve(t, g)
	i := slices.IndexFunc(g.Graveyard(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == chameleon })
	if i < 0 {
		t.Fatalf("Graveyard(0) = %q, want Chameleon in it", names(g, g.Graveyard(0)))
	}
	if err := g.CastSpell(0, g.Graveyard(0)[i], engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMayhem}}); err != nil {
		t.Fatalf("CastSpell(0, Chameleon) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	permanents := g.Permanents(0)
	copied := permanents[len(permanents)-1]
	if power := mustObject(t, g, copied).Power; mustObject(t, g, copied).Name != chameleon || power != 2 || len(permanents) != 6 {
		t.Errorf("Permanents(0) = %q, the last with power %d, want Chameleon entered as a 2/2 copy of Grizzly Bears", names(g, permanents), power)
	}
}
