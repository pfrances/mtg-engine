package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTrumpetingCarnosaurDealsDamageFromTheHand checks "{2}{R}, Discard this card: It deals 3 damage to target creature or planeswalker.": the Carnosaur, discarded as the cost,
// still deals the damage.
func TestTrumpetingCarnosaurDealsDamageFromTheHand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Trumpeting Carnosaur"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mountain"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Liliana, Death's Majesty", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 5)}},
	})
	carnosaur, liliana := g.Hand(0)[0], g.Permanents(1)[0]

	options := g.ActivationOptions(0, carnosaur, listedAbility(t, g, carnosaur, 0), engine.CastChoices{})
	if len(options.Modes) != 1 || len(options.Modes[0].Targets) != 1 || !slices.Equal(options.Modes[0].Targets[0].Candidates, []model.Target{model.TargetObject(liliana)}) {
		t.Fatalf("ActivationOptions() = %+v, want one target, among Liliana alone", options)
	}
	if err := g.ActivateAbility(0, carnosaur, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(liliana)}}}); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if o, _ := g.Object(liliana); o.Counters.Of(model.CounterKindLoyalty) != 2 {
		t.Errorf("Liliana has %d loyalty counters, want 2", o.Counters.Of(model.CounterKindLoyalty))
	}
	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != "Trumpeting Carnosaur" {
		t.Errorf("player 0's graveyard = %v, want the discarded Carnosaur", got)
	}
}

// TestTrumpetingCarnosaurOffersNoTargetOnTheBattlefield checks that the ability, which discards the card, has nothing to choose for the Carnosaur on the battlefield.
func TestTrumpetingCarnosaurOffersNoTargetOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Trumpeting Carnosaur"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Trumpeting Carnosaur"}},
	})

	discard := listedAbility(t, g, g.Hand(0)[0], 0) // listed for the card in the hand alone
	if options := g.ActivationOptions(0, g.Permanents(0)[0], discard, engine.CastChoices{}); len(options.Modes) != 0 {
		t.Errorf("ActivationOptions() = %+v, want none", options)
	}
}
