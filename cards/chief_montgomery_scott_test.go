package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChiefScottPutsACardOfHisHandWithACounterForEachDifferentlyNamedLand checks "{6}, {T}: You may put a creature or Spacecraft card from your hand onto
// the battlefield. It enters with X additional +1/+1 counters on it if it's a creature and X additional charge counters on it if it's a Spacecraft, where X is
// the number of differently named lands you control.", with two differently named lands among six.
func TestChiefScottPutsACardOfHisHandWithACounterForEachDifferentlyNamedLand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		card    string
		counter model.CounterKind
		other   model.CounterKind
	}{
		{card: "Grizzly Bears", counter: model.CounterKindPlusOnePlusOne, other: model.CounterKindCharge},
		{card: "U.S.S. Farragut, Bold Explorer", counter: model.CounterKindCharge, other: model.CounterKindPlusOnePlusOne},
	}
	for _, tc := range tests {
		t.Run(tc.card, func(t *testing.T) {
			t.Parallel()

			var asked [][2]int
			g := mustGameChoosingAt(t, takingMost{asked: &asked}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.card}}, {Life: 20}},
				Battlefield: permanentsNamed("Chief Montgomery Scott", "Island", "Island", "Island", "Forest", "Forest", "Forest"),
			})
			scott := mustPermanentNamed(t, g, 0, "Chief Montgomery Scott").ID
			if err := g.ActivateAbility(0, scott, 0, engine.CastChoices{}); err != nil {
				t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			put := mustPermanentNamed(t, g, 0, tc.card)
			if put.Counters.Of(tc.counter) != 2 || put.Counters.Of(tc.other) != 0 {
				t.Errorf("%s has %d and %d counters, want 2 and 0", tc.card, put.Counters.Of(tc.counter), put.Counters.Of(tc.other))
			}
		})
	}
}
