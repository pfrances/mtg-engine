package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestFlameOnCountsTheNoncreatureNonlandCardsOfYourGraveyard checks "Put X +1/+1 counters on target creature, where X is the number of noncreature, nonland cards
// in your graveyard. It gains flying until end of turn.".
func TestFlameOnCountsTheNoncreatureNonlandCardsOfYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Flame On!"}, with(lands("Mountain", 5), "Grizzly Bears")...)
	s.Players[0].Graveyard = []string{"Opt", "Mind Stone", "Hill Giant", "Forest"}
	s.Players[1].Graveyard = []string{"Opt"}
	g := mustGameAt(t, s)

	mustCast(t, g, "Flame On!", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := [2]any{bears.Counters.Of(model.CounterKindPlusOnePlusOne), bears.Keywords.Has(model.KeywordFlying)}; got != [2]any{2, true} {
		t.Errorf("counters and flying = %v, want [2 true]", got)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordFlying) {
		t.Error("Grizzly Bears still flies after the turn")
	}
}
