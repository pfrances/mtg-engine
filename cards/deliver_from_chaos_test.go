package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestDeliverFromChaosExilesAndCreatesBorgsEqualToTheManaValue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Deliver from Chaos"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"},
			{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Permanents(1)[0])}}}); err != nil {
		t.Fatalf("CastSpell(0, Deliver from Chaos) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Permanents(0))[5:], []string{"Borg Token", "Borg Token", "Borg Token", "Borg Token"}; !slices.Equal(got, want) {
		t.Errorf("new permanents = %q, want %q: the Giant's mana value", got, want)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Exile() = %q, want the Giant", got)
	}
}
