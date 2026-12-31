package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestReclamationSpecialistDrawsForAnArtifactCreatureSacrificed checks "{1}, Sacrifice an artifact creature: Draw a card.".
func TestReclamationSpecialistDrawsForAnArtifactCreatureSacrificed(t *testing.T) {
	t.Parallel()

	for named, legal := range map[string]bool{"Reconnaissance Partition": true, "Grizzly Bears": false, "Sol Ring": false} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
			Battlefield: append(permanentsNamed("Reclamation Specialist", "Grizzly Bears", "Sol Ring", "Island"), engine.Permanent{Card: "Reconnaissance Partition", Counters: model.CountersOf(model.CounterKindCharge, 2)}),
		})
		specialist := mustPermanentNamed(t, g, 0, "Reclamation Specialist").ID

		err := g.ActivateAbility(0, specialist, 0, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, named).ID}})

		if got := err == nil; got != legal {
			t.Errorf("sacrificing %s: ActivateAbility returned error %v, want legal = %t", named, err, legal)
		}
		if !legal {
			continue
		}
		mustResolveStack(t, g)
		if got := len(g.Hand(0)); got != 1 {
			t.Errorf("len(Hand(0)) = %d, want 1", got)
		}
	}
}
