package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestTemperedSteelBoostsYourArtifactCreaturesAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Tempered Steel"}, {Card: "Command Subadjunct"}, {Card: "Grizzly Bears"},
			{Card: "Command Subadjunct", Owner: 1, EnteredUnder: 1},
		},
	})

	for name, want := range map[model.ObjectID][2]int{g.Permanents(0)[1]: {4, 3}, g.Permanents(0)[2]: {2, 2}, g.Permanents(1)[0]: {2, 1}} {
		if o, _ := g.Object(name); o.Power != want[0] || o.Toughness != want[1] {
			t.Errorf("%s of player %d is %d/%d, want %d/%d", o.Name, o.Controller, o.Power, o.Toughness, want[0], want[1])
		}
	}
}
