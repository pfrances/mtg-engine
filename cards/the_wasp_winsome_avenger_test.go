package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const wasp = "The Wasp, Winsome Avenger"

// TestTheWaspShieldsATargetHeroAsSheEnters checks "Flash", "Flying" and "When The Wasp enters, target Hero gains hexproof until end of turn.".
func TestTheWaspShieldsATargetHeroAsSheEnters(t *testing.T) {
	t.Parallel()

	const patriot = "Patriot, Shield Wielder"
	s := mainPhase([]string{wasp}, permanentsNamed("Island", "Island", "Grizzly Bears", patriot)...)
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears", patriot}, s)

	mustCastFromHandAndResolve(t, g)

	if !mustPermanentNamed(t, g, 0, patriot).Keywords.Has(model.KeywordHexproof) {
		t.Error("the Hero has no hexproof")
	}
	if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordHexproof) {
		t.Error("a creature that is no Hero has hexproof")
	}
	got := mustPermanentNamed(t, g, 0, wasp)
	if !got.Keywords.Has(model.KeywordFlash) || !got.Keywords.Has(model.KeywordFlying) {
		t.Errorf("keywords = %v, want flash and flying", got.Keywords)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if mustPermanentNamed(t, g, 0, patriot).Keywords.Has(model.KeywordHexproof) {
		t.Error("the Hero still has hexproof next turn")
	}
}

// TestTheWaspTapsACreatureOfTheDefendingPlayer checks "Whenever The Wasp attacks, tap target creature defending player controls.".
func TestTheWaspTapsACreatureOfTheDefendingPlayer(t *testing.T) {
	t.Parallel()

	perms := permanentsNamed(wasp, "Grizzly Bears", "Hill Giant")
	perms[1].Owner, perms[1].EnteredUnder = 2, 2
	perms[2].Owner, perms[2].EnteredUnder = 1, 1
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears", "Hill Giant"}, threePlayers(perms...))

	mustAttackWith(t, g, []string{wasp}, []model.PlayerID{1})

	if !mustPermanentNamed(t, g, 1, "Hill Giant").Tapped {
		t.Error("the defending player's creature isn't tapped")
	}
	if mustPermanentNamed(t, g, 2, "Grizzly Bears").Tapped {
		t.Error("another player's creature is tapped")
	}
}
