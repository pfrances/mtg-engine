package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestHiveMindCoprocessorPaysOneLifeToDraw(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		chooser    engine.Chooser
		life, hand int
	}{
		{name: "paid", life: 19, hand: 1},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPayLife}}, life: 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustHitWith(t, tc.chooser, "Hive Mind Coprocessor")

			if g.Life(0) != tc.life || len(g.Hand(0)) != tc.hand {
				t.Errorf("Life(0), len(Hand(0)) = %d, %d, want %d, %d", g.Life(0), len(g.Hand(0)), tc.life, tc.hand)
			}
		})
	}
}
