package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDoctorDoomHasATargetVillainConniveAtTheBeginningOfCombat checks "At the beginning of combat on your turn, target Villain you control gains menace until end of turn.
// It connives." and "Whenever you discard one or more land cards, each opponent loses 2 life.": the Forest it connives with is discarded.
func TestDoctorDoomHasATargetVillainConniveAtTheBeginningOfCombat(t *testing.T) {
	t.Parallel()

	for discarded, tc := range map[string]struct{ life, counters int }{"Forest": {life: 18}, "Grizzly Bears": {life: 20, counters: 1}} {
		t.Run(discarded, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, targeting{"Iron Monger, Sadistic Tycoon"}, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(discarded)}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Doctor Doom, King of Latveria"}, {Card: "Iron Monger, Sadistic Tycoon"}},
			})

			mustPassTo(t, g, 3, model.StepBeginningOfCombat)
			mustResolveStack(t, g)

			monger := mustPermanentNamed(t, g, 0, "Iron Monger, Sadistic Tycoon")
			if !monger.Keywords.Has(model.KeywordMenace) {
				t.Error("the target has no menace")
			}
			// Iron Monger, itself a Villain, triggers on its conniving whatever is discarded.
			if got := monger.Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters+1 {
				t.Errorf("+1/+1 counters on the target = %d, want %d", got, tc.counters+1)
			}
			if got := mustPlayer(t, g, 1).Life; got != tc.life {
				t.Errorf("Player(1).Life = %d, want %d", got, tc.life)
			}
		})
	}
}

// TestDoctorDoomTargetsAVillainYouControlAlone checks "target Villain you control": neither the creature that is none nor the opponent's Villain.
func TestDoctorDoomTargetsAVillainYouControlAlone(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears", "Prowler, Clawed Thief"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Doctor Doom, King of Latveria"}, {Card: "Grizzly Bears"}, {Card: "Prowler, Clawed Thief", Owner: 1, EnteredUnder: 1},
		},
	})

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	doom := mustPermanentNamed(t, g, 0, "Doctor Doom, King of Latveria")
	if !doom.Keywords.Has(model.KeywordMenace) || mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordMenace) {
		t.Error("want Doctor Doom, the one Villain of yours, to be the target")
	}
}
