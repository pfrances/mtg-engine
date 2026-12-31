package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestStarshipEnterpriseGetsFourChargeCountersAsALandEnters checks "Landfall — Whenever a land you control enters, put four charge counters on Starship Enterprise.".
func TestStarshipEnterpriseGetsFourChargeCountersAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, landfallStart("Starship Enterprise"))

	mustPlayFirstAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Starship Enterprise").Counters.Of(model.CounterKindCharge); got != 4 {
		t.Errorf("Starship Enterprise has %d charge counters, want 4", got)
	}
}

// TestStarshipEnterpriseDrawsAsManyCardsAsItDealsCombatDamage checks "Whenever Starship Enterprise deals combat damage to a player, draw that many cards.", and
// "16+ | Flying": at 16 charge counters it is a 4/6 creature (702.184).
func TestStarshipEnterpriseDrawsAsManyCardsAsItDealsCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest", "Forest", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Starship Enterprise", Counters: model.CountersOf(model.CounterKindCharge, 16)}},
	})

	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 16 {
		t.Errorf("Player(1).Life = %d, want 16", got)
	}
	if got := len(g.Hand(0)); got != 4 {
		t.Errorf("Hand(0) has %d cards, want 4", got)
	}
}

// TestStarshipEnterpriseDrawsNothingBelowSixteenChargeCounters checks that the combat damage ability is printed in the "16+" striation, so the Starship has it
// only from 16 charge counters (722.2, 722.2a). No catalog card makes an artifact a creature, so the test's own Probe Animator does.
func TestStarshipEnterpriseDrawsNothingBelowSixteenChargeCounters(t *testing.T) {
	t.Parallel()

	g := mustAnimatedArtifactsGame(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Starship Enterprise"}, {Card: "Probe Animator"}},
	})

	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Errorf("Player(1).Life = %d, want 17", got)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("Hand(0) has %d cards, want 0", got)
	}
}
