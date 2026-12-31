package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const talonJet = "Royal Talon Fighter Jet"

// TestRoyalTalonFighterJetMakesASoldierForEachCounterAsItEntersAndAttacks checks "Flying", "This Vehicle enters with X +1/+1 counters on it.", "Whenever this
// Vehicle enters or attacks, create a number of 1/1 white Soldier creature tokens equal to the number of +1/+1 counters on it." and "Crew 2".
func TestRoyalTalonFighterJetMakesASoldierForEachCounterAsItEntersAndAttacks(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{talonJet}, with(nil, "Plains", "Plains", "Plains", "Plains", "Hill Giant")...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("CastSpell(0, Royal Talon Fighter Jet) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantCounters(t, g, talonJet, 2)
	if got := countNamed(g, 0, "Soldier Token"); got != 2 {
		t.Errorf("Soldiers after it entered = %d, want 2", got)
	}
	jet := mustPermanentNamed(t, g, 0, talonJet)
	if !jet.Keywords.Has(model.KeywordFlying) {
		t.Error("the jet doesn't fly")
	}
	crew := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}}
	mustPassTo(t, g, 5, model.StepBeginningOfCombat)
	mustActivate(t, g, talonJet, 3, crew)
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, talonJet).ID, Defender: 1})
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Soldier Token"); got != 4 {
		t.Errorf("Soldiers after it attacked = %d, want 4", got)
	}
}
