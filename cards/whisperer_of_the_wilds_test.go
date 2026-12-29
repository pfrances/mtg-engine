package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestWhispererOfTheWildsAddsTwoManaOnlyWithACreatureOfPower4OrGreaterOfYours(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		yours, theirs string
		may           bool
	}{
		{"Grizzly Bears", "Serra Angel", false},
		{"Serra Angel", "Grizzly Bears", true},
	} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
			Battlefield: []engine.Permanent{
				{Card: "Whisperer of the Wilds"}, {Card: test.yours}, {Card: test.theirs, Owner: 1, EnteredUnder: 1},
			},
		})

		err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Whisperer of the Wilds").ID, engine.ManaChoice{Ability: 1})

		if (err == nil) != test.may {
			t.Errorf("TapForMana() for {G}{G} with your %s returned error %v, want it allowed: %t", test.yours, err, test.may)
		}
		if test.may && mustPlayer(t, g, 0).ManaPool[model.ColorGreen] != 2 {
			t.Errorf("Player(0).ManaPool[green] = %d, want 2", mustPlayer(t, g, 0).ManaPool[model.ColorGreen])
		}
	}
}
