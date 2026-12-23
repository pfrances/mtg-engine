package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLoveSongOfNightAndDayHasYouAndAnOpponentDrawTwoCards checks chapter I, "You and target opponent each draw two cards", read ahead's first chapter.
func TestLoveSongOfNightAndDayHasYouAndAnOpponentDrawTwoCards(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Love Song of Night and Day"}, Library: library},
			{Life: 20, Library: library},
		},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
	})

	mustCastFromHandAndResolve(t, g)

	if got0, got1 := len(g.Hand(0)), len(g.Hand(1)); got0 != 2 || got1 != 2 {
		t.Errorf("len(Hand(0)), len(Hand(1)) = %d, %d, want 2, 2", got0, got1)
	}
}

// TestLoveSongOfNightAndDaysLastChaptersMakeABirdAndPutCounters checks chapter II, "Create a 1/1 white Bird creature token with flying", and chapter III,
// "Put a +1/+1 counter on each of up to two target creatures".
func TestLoveSongOfNightAndDaysLastChaptersMakeABirdAndPutCounters(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{{Life: 20, Library: islands}, {Life: 20, Library: islands}},
		Battlefield: []engine.Permanent{
			{Card: "Love Song of Night and Day", Counters: model.CountersOf(model.CounterKindLore, 1)}, {Card: "Grizzly Bears"},
		},
	})

	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustResolveStack(t, g)

	var counted []string
	for _, id := range g.Permanents(0) {
		if o, _ := g.Object(id); o.Counters.Of(model.CounterKindPlusOnePlusOne) == 1 {
			counted = append(counted, o.Name)
		}
	}
	if len(counted) != 2 {
		t.Errorf("creatures with a +1/+1 counter = %q, want Grizzly Bears and the Bird", counted)
	}
}

// allTargets chooses as many targets as may be, and as [engine.DefaultChooser] does otherwise.
type allTargets struct{}

func (allTargets) Choose(g *engine.Game, c engine.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(g, c)
	}
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}
