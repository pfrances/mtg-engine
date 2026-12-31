package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTirelessTrackerInvestigatesAsALandEntersAndGrowsAsItsClueIsSacrificed checks "Landfall — Whenever a land you control enters, investigate." and
// "Whenever you sacrifice a Clue, put a +1/+1 counter on this creature.": the Clue is sacrificed to draw a card.
func TestTirelessTrackerInvestigatesAsALandEntersAndGrowsAsItsClueIsSacrificed(t *testing.T) {
	t.Parallel()

	s := landfallStart("Tireless Tracker", "Forest")
	s.Players[0].Library = engine.NewLibrary("Island")
	g := mustGameAt(t, s)

	mustPlayFirstAndResolve(t, g)
	clue := mustPermanentNamed(t, g, 0, "Clue Token").ID
	if err := g.ActivateAbility(0, clue, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Clue Token) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	tracker := mustPermanentNamed(t, g, 0, "Tireless Tracker").ID
	if counters, hand := mustObject(t, g, tracker).Counters.Of(model.CounterKindPlusOnePlusOne), len(g.Hand(0)); counters != 1 || hand != 1 {
		t.Errorf("Tireless Tracker has %d counters and the hand %d cards, want 1 and 1", counters, hand)
	}
}

// TestTirelessTrackerDoesNotGrowAsAnotherPermanentIsSacrificed checks "Whenever you sacrifice a Clue": Evolving Wilds is none.
func TestTirelessTrackerDoesNotGrowAsAnotherPermanentIsSacrificed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Tireless Tracker", "Evolving Wilds"),
	})
	wilds := mustPermanentNamed(t, g, 0, "Evolving Wilds").ID

	if err := g.ActivateAbility(0, wilds, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Evolving Wilds) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	tracker := mustPermanentNamed(t, g, 0, "Tireless Tracker").ID
	if got := mustObject(t, g, tracker).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Tireless Tracker has %d counters, want 0", got)
	}
}
