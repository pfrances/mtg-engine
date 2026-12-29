package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCultivatorsCaravanIsAnArtifactCreatureOnceCrewed checks "Crew 3": tapping creatures of total power 3 makes the Caravan a 5/5 artifact creature.
func TestCultivatorsCaravanIsAnArtifactCreatureOnceCrewed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Cultivator's Caravan", "Grizzly Bears", "Grizzly Bears"),
	})
	caravan, bears := g.Permanents(0)[0], g.Permanents(0)[1:]

	if err := g.ActivateAbility(0, caravan, 1, engine.CastChoices{Paid: bears}); err != nil {
		t.Fatalf("ActivateAbility(0, Cultivator's Caravan, crew) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	o, _ := g.Object(caravan)
	if !o.Types.Has(model.CardTypeCreature) || !o.Types.Has(model.CardTypeArtifact) || o.Power != 5 || o.Toughness != 5 {
		t.Errorf("the Caravan is %v %d/%d, want a 5/5 artifact creature", o.Types, o.Power, o.Toughness)
	}
}
