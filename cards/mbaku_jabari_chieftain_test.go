package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMBakuCrownsAnOpponentWhileThereIsNoMonarchAndPumpsWhoAttacksThem checks both its abilities.
// M'Baku attacks before there is a monarch, then once the opponent is.
func TestMBakuCrownsAnOpponentWhileThereIsNoMonarchAndPumpsWhoAttacksThem(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("M'Baku, Jabari Chieftain")...))
	mustAttackWithFirstAndResolve(t, g)
	mbaku := mustPermanentNamed(t, g, 0, "M'Baku, Jabari Chieftain").ID
	if power := mustObject(t, g, mbaku).Power; power != 4 {
		t.Errorf("Object(M'Baku).Power attacking with no monarch = %d, want 4", power)
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	wantMonarch(t, g, 1)

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustAttackWithFirstAndResolve(t, g)

	o := mustPermanentNamed(t, g, 0, "M'Baku, Jabari Chieftain")
	if mustObject(t, g, o.ID).Power != 5 || mustObject(t, g, o.ID).Toughness != 4 || !o.Keywords.Has(model.KeywordTrample) {
		t.Errorf("M'Baku attacking the monarch = %d/%d with trample %v, want a 5/4 with trample", mustObject(t, g, o.ID).Power, mustObject(t, g, o.ID).Toughness, o.Keywords.Has(model.KeywordTrample))
	}
}

// TestMBakuCrownsNobodyWhileThereIsAMonarch checks "if there is no monarch".
func TestMBakuCrownsNobodyWhileThereIsAMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, monarchStart(nil, permanentsNamed("M'Baku, Jabari Chieftain", "Throne of the High City", "Forest", "Forest", "Forest", "Forest")...))
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Throne of the High City").ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Throne of the High City) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	wantMonarch(t, g, 0)
}
