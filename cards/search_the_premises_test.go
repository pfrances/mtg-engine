package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSearchThePremisesInvestigatesForEachCreatureAttackingYouOrYourPlaneswalker checks "Whenever a creature attacks you or a planeswalker you control, investigate.":
// two creatures attack player 1, one of them their planeswalker.
func TestSearchThePremisesInvestigatesForEachCreatureAttackingYouOrYourPlaneswalker(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"},
			{Card: "Search the Premises", Owner: 1, EnteredUnder: 1},
			{Card: "Vraska, Betrayal's Sting", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 6)},
		},
	})
	bears, giant, walker := g.Permanents(0)[0], g.Permanents(0)[1], mustPermanentNamed(t, g, 1, "Vraska, Betrayal's Sting").ID
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1}, engine.Attack{Attacker: giant, Defender: 1, Planeswalker: walker})
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Clue Token"); got != 2 {
		t.Errorf("Clue Tokens = %d, want 2", got)
	}
}

// TestSearchThePremisesDoesntInvestigateForAnAttackOnAnotherPlayer checks "attacks you or a planeswalker you control".
func TestSearchThePremisesDoesntInvestigateForAnAttackOnAnotherPlayer(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Search the Premises", Owner: 1, EnteredUnder: 1}},
	})
	bears := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 2})
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Clue Token"); got != 0 {
		t.Errorf("Clue Tokens = %d, want 0", got)
	}
}
