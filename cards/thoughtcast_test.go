package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestThoughtcastCostsLessForEachArtifactYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Thoughtcast"}, Library: engine.NewLibrary("Plains", "Plains")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Darksteel Myr"}, {Card: "Eon Hub"}, {Card: "Command Subadjunct"}, {Card: "Darksteel Myr", Owner: 1, EnteredUnder: 1}},
	})
	mustCastFromHandAndResolve(t, g)

	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
	for _, id := range g.Permanents(0)[:2] {
		if o, _ := g.Object(id); !o.Tapped {
			t.Errorf("an Island is untapped: your three artifacts leave {1}{U} to pay")
		}
	}
}
