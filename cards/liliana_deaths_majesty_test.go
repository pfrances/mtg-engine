package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLilianasReturnedCreatureIsBlackInAdditionToItsOtherColors checks "That creature is a black Zombie in addition to its other colors and types." (105.3): the red
// Hill Giant is red and black, which Bad Moon's "Black creatures get +1/+1." reads.
func TestLilianasReturnedCreatureIsBlackInAdditionToItsOtherColors(t *testing.T) {
	t.Parallel()

	g, giant := mustReanimate(t, engine.DefaultChooser{}, "Hill Giant", engine.Permanent{Card: "Bad Moon"})

	o := mustObject(t, g, giant)
	if want := model.NewColors(model.ColorRed, model.ColorBlack); o.Colors != want || o.Power != 4 {
		t.Errorf("Hill Giant returned by Liliana: colors %v and power %d, want %v and 4", o.Colors, o.Power, want)
	}
}

// TestLilianasReturnedCreatureIsASourceOfBlack checks that Meteor Golem, colorless as printed and black as Liliana returns it, can't target with "destroy target
// nonland permanent an opponent controls" a creature with hexproof from black (702.11d), which Skrelv gives it in response; hexproof from red doesn't stop it.
func TestLilianasReturnedCreatureIsASourceOfBlack(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		from      model.Color
		destroyed bool
	}{
		{from: model.ColorBlack},
		{from: model.ColorRed, destroyed: true},
	} {
		t.Run(tc.from.String(), func(t *testing.T) {
			t.Parallel()

			theirs := []engine.Permanent{{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, {Card: "Skrelv, Defector Mite", Owner: 1, EnteredUnder: 1}}
			g, _ := mustReanimate(t, colorPicker{color: tc.from}, "Meteor Golem", theirs...)
			giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
			mustPass(t, g, 0) // the trigger is on the stack, and player 1 may respond
			if err := g.ActivateAbility(1, mustPermanentNamed(t, g, 1, "Skrelv, Defector Mite").ID, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant)}}}); err != nil {
				t.Fatalf("ActivateAbility(1, Skrelv) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := permanentsCount(g, "Hill Giant") == 0; got != tc.destroyed {
				t.Errorf("Hill Giant destroyed by Meteor Golem with hexproof from %v = %t, want %t", tc.from, got, tc.destroyed)
			}
		})
	}
}

// mustReanimate has player 0, with the permanents besides Liliana, activate her −3 on the creature card of their graveyard and resolve it alone.
// It returns the game, played with the chooser, and the creature returned.
func mustReanimate(t *testing.T, chooser engine.Chooser, creature string, permanents ...engine.Permanent) (*engine.Game, model.ObjectID) {
	t.Helper()

	liliana := engine.Permanent{Card: "Liliana, Death's Majesty", Counters: model.CountersOf(model.CounterKindLoyalty, 5)}
	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{creature}}, {Life: 20}},
		Battlefield: append([]engine.Permanent{liliana}, permanents...),
	})
	mustActivate(t, g, "Liliana, Death's Majesty", 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[0])}}})
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	return g, mustPermanentNamed(t, g, 0, creature).ID
}
