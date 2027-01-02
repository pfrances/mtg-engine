package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const hercules = "Hercules, Olympian Hero"

// herculesBlockedByTwoElves is a game where Hercules has attacked, two Llanowar Elves have blocked him and the combat damage has been dealt.
func herculesBlockedByTwoElves(t *testing.T) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepDeclareAttackers,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: hercules}, {Card: hawkeye},
			{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1},
			{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1},
		},
	})
	id := mustPermanentNamed(t, g, 0, hercules).ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: id, Defender: 1})
	mustResolveStack(t, g)
	passRound(t, g)
	blockers := g.Permanents(1)
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[0], Attacker: id}, model.Block{Blocker: blockers[1], Attacker: id})
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)
	return g, id
}

// TestHerculesGetsCountersTheFirstTimeHeIsDealtDamageEachTurn checks "Whenever Hercules attacks, put a +1/+1 counter on him. He gains indestructible until end of turn."
// and "Whenever Hercules is dealt damage for the first time each turn, put that many +1/+1 counters on him.": the damage two blockers deal at once is one time.
func TestHerculesGetsCountersTheFirstTimeHeIsDealtDamageEachTurn(t *testing.T) {
	t.Parallel()

	g, id := herculesBlockedByTwoElves(t)
	counters := func() int { return mustObject(t, g, id).Counters.Of(model.CounterKindPlusOnePlusOne) }
	if got := counters(); got != 3 {
		t.Fatalf("+1/+1 counters on Hercules after he attacked and two Llanowar Elves dealt him damage = %d, want 3", got)
	}
	if !mustObject(t, g, id).Keywords.Has(model.KeywordIndestructible) {
		t.Error("Hercules hasn't indestructible after he attacked")
	}

	mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(id))
	if got := counters(); got != 3 {
		t.Errorf("+1/+1 counters on Hercules after he is dealt damage again this turn = %d, want 3", got)
	}

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(id))
	if got := counters(); got != 4 {
		t.Errorf("+1/+1 counters on Hercules after he is dealt damage on a later turn = %d, want 4", got)
	}
}
