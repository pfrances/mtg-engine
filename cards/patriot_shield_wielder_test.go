package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestPatriotShieldsAnotherCreatureYouControlUntilEndOfTurn checks "{2}, {T}: Another target creature you control gets +2/+0 and gains hexproof until end of turn.".
func TestPatriotShieldsAnotherCreatureYouControlUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Hill Giant"), "Patriot, Shield Wielder", "Grizzly Bears", "Island", "Island")...))
	patriot := mustPermanentNamed(t, g, 0, "Patriot, Shield Wielder").ID
	for _, name := range []struct {
		player model.PlayerID
		card   string
	}{{0, "Patriot, Shield Wielder"}, {1, "Hill Giant"}} {
		target := mustPermanentNamed(t, g, name.player, name.card).ID
		if err := g.ActivateAbility(0, patriot, 0, targetingObject(target)); err == nil {
			t.Errorf("ActivateAbility(0, Patriot) at %s returned no error, want it refused", name.card)
		}
	}

	mustActivateAndResolve(t, g, "Patriot, Shield Wielder", 0, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	wantStats(t, g, model.KeywordHexproof, stats{0, "Grizzly Bears", 4, 2, true})
	if !mustPermanentNamed(t, g, 0, "Patriot, Shield Wielder").Tapped || tappedPermanents(g) != 3 {
		t.Errorf("%d permanents are tapped, want Patriot and the two Islands that paid {2}", tappedPermanents(g))
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	wantStats(t, g, model.KeywordHexproof, stats{0, "Grizzly Bears", 2, 2, false})
}
