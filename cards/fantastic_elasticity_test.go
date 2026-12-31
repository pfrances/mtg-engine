package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFantasticElasticityReturnsANonlandPermanentOrAnInstantOrSorceryCard checks its two modes: "Return target nonland permanent to its owner's hand." and "Return
// target instant or sorcery card from your graveyard to your hand.".
func TestFantasticElasticityReturnsANonlandPermanentOrAnInstantOrSorceryCard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Fantastic Elasticity"}, with(theirs("Hill Giant", "Plains"), "Island", "Island", "Island")...)
	s.Players[0].Graveyard = []string{"Opt", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Opt"}
	g := mustGameAt(t, s)
	cast := func(mode int, target model.ObjectID) error {
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{mode}, Targets: [][]model.Target{{model.TargetObject(target)}}})
	}

	for name, illegal := range map[string]struct {
		mode   int
		target model.ObjectID
	}{
		"a land":                     {0, mustPermanentNamed(t, g, 1, "Plains").ID},
		"a creature card":            {1, g.Graveyard(0)[1]},
		"an opponent's instant card": {1, g.Graveyard(1)[0]},
	} {
		if err := cast(illegal.mode, illegal.target); err == nil {
			t.Fatalf("CastSpell targeting %s returned no error", name)
		}
	}
	if err := cast(1, g.Graveyard(0)[0]); err != nil {
		t.Fatalf("CastSpell(0, Fantastic Elasticity) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Opt"}) {
		t.Errorf("Hand(0) = %q, want Opt", got)
	}
}

// TestFantasticElasticityReturnsAPermanentToItsOwnersHand checks the first mode.
func TestFantasticElasticityReturnsAPermanentToItsOwnersHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Fantastic Elasticity"}, with(theirs("Hill Giant"), "Island", "Island", "Island")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}}}); err != nil {
		t.Fatalf("CastSpell(0, Fantastic Elasticity) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Hand(1)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Hand(1) = %q, want Hill Giant", got)
	}
}
