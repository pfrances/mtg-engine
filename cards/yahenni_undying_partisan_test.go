package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestYahenniGrowsWhenAnOpponentsCreatureDies checks "Whenever a creature an opponent controls dies, put a +1/+1 counter on Yahenni." and
// "Sacrifice another creature: Yahenni gains indestructible until end of turn.".
func TestYahenniGrowsWhenAnOpponentsCreatureDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Go for the Throat"}, with(opponents("Hill Giant"), "Yahenni, Undying Partisan", "Grizzly Bears", "Swamp", "Swamp", "Swamp")...))
	yahenni := mustPermanentNamed(t, g, 0, "Yahenni, Undying Partisan").ID
	counters := func() int { return mustObject(t, g, yahenni).Counters.Of(model.CounterKindPlusOnePlusOne) }

	mustCast(t, g, "Go for the Throat", model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID))
	mustResolveStack(t, g)
	if got := counters(); got != 1 {
		t.Errorf("after an opponent's creature died, Yahenni has %d counters, want 1", got)
	}

	if err := g.ActivateAbility(0, yahenni, 1, engine.CastChoices{Paid: []model.ObjectID{yahenni}}); err == nil {
		t.Errorf("ActivateAbility(0, Yahenni) sacrificing itself returned no error, want one")
	}
	mustActivate(t, g, "Yahenni, Undying Partisan", 1, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID}})
	mustResolveStack(t, g)

	if !mustObject(t, g, yahenni).Keywords.Has(model.KeywordIndestructible) {
		t.Errorf("Yahenni has no indestructible")
	}
	if got := counters(); got != 1 {
		t.Errorf("after your own creature died, Yahenni has %d counters, want 1", got)
	}
}
