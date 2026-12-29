package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestLocutusTheOneWhoSpeaksIsDiscardedToDealDamageAndGainLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Locutus, the One Who Speaks"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Swamp"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}},
	})
	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Permanents(1)[0])}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Locutus) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if mustPlayer(t, g, 0).Life != 22 || len(g.Permanents(1)) != 0 || len(g.Graveyard(0)) != 1 {
		t.Errorf("Player(0).Life = %d, Permanents(1) = %q, Graveyard(0) = %q, want 22, the Bears dead and Locutus discarded", mustPlayer(t, g, 0).Life, names(g, g.Permanents(1)), names(g, g.Graveyard(0)))
	}
}

func TestLocutusTheOneWhoSpeaksBoostsArtifactCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Locutus, the One Who Speaks"}, {Card: "Grizzly Bears"}},
	})

	for i, want := range [][2]int{{2, 2}, {2, 2}} {
		if o, _ := g.Object(g.Permanents(0)[i]); o.Power != want[0] || o.Toughness != want[1] {
			t.Errorf("%s is %d/%d, want %d/%d", o.Name, o.Power, o.Toughness, want[0], want[1])
		}
	}
}
