package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestOkoyeGivesTheCreatureItCountersDoubleStrikeAndTrampleAsItAttacksTheMonarch has the opponent take the throne, then Okoye's target attack them.
func TestOkoyeGivesTheCreatureItCountersDoubleStrikeAndTrampleAsItAttacksTheMonarch(t *testing.T) {
	t.Parallel()

	battlefield := append(permanentsNamed("Grizzly Bears", "Okoye, Mighty and Adored"), theirs("Throne of the High City", "Forest", "Forest", "Forest", "Forest")...)
	g := mustGameAt(t, monarchStart(nil, battlefield...))
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, mustPermanentNamed(t, g, 1, "Throne of the High City").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	mustAttackWithFirstAndResolve(t, g)

	o := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if mustObject(t, g, o.ID).Power != 3 || !o.Keywords.Has(model.KeywordDoubleStrike) || !o.Keywords.Has(model.KeywordTrample) {
		t.Errorf("Grizzly Bears attacking the monarch = power %d, double strike %t, trample %t, want 3, true, true",
			mustObject(t, g, o.ID).Power, o.Keywords.Has(model.KeywordDoubleStrike), o.Keywords.Has(model.KeywordTrample))
	}
}

// TestOkoyeCrownsYouAndItsTargetGainsNothingAttackingAPlayerWhoIsNotTheMonarch checks its entering, then "attacks the monarch".
func TestOkoyeCrownsYouAndItsTargetGainsNothingAttackingAPlayerWhoIsNotTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart([]string{"Okoye, Mighty and Adored"}, permanentsNamed("Grizzly Bears", "Forest", "Forest", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Okoye, Mighty and Adored")
	wantMonarch(t, g, 0)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	mustAttackWithFirstAndResolve(t, g)

	if o := mustPermanentNamed(t, g, 0, "Grizzly Bears"); o.Keywords.Has(model.KeywordDoubleStrike) {
		t.Error("Grizzly Bears has double strike attacking a player who isn't the monarch")
	}
}
