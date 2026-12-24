package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChainReactionDealsEachCreatureDamageEqualToTheCreaturesOnTheBattlefield checks "Chain Reaction deals X damage to each creature, where X is the number of
// creatures on the battlefield.": three creatures, two players' and no land, so 3 damage kills the two with toughness up to 3 and not the Wall of Omens.
func TestChainReactionDealsEachCreatureDamageEqualToTheCreaturesOnTheBattlefield(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Chain Reaction"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain", "Grizzly Bears", "Wall of Omens"),
			engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
	}
	g := mustGameAt(t, s)

	mustCast(t, g, "Chain Reaction")
	mustResolveStack(t, g)

	if wall := mustPermanentNamed(t, g, 0, "Wall of Omens"); wall.Damage != 3 {
		t.Errorf("Wall of Omens has %d damage, want 3", wall.Damage)
	}
	graveyard := names(g, g.Graveyard(0))
	slices.Sort(graveyard)
	if want := []string{"Chain Reaction", "Grizzly Bears"}; !slices.Equal(graveyard, want) {
		t.Errorf("Graveyard(0) = %q, want %q", graveyard, want)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}
