package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestVicFontaineGivesOneOrTwoCreaturesPowerAndLifelink checks "Whenever you draw your second card each turn, one or two target creatures each get +2/+0
// and gain lifelink until end of turn.".
func TestVicFontaineGivesOneOrTwoCreaturesPowerAndLifelink(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name    string
		chooser engine.Chooser
		pumped  int
	}{
		{name: "as_few_as_may_be", chooser: fewestTargets{}, pumped: 1},
		{name: "as_many_as_may_be", chooser: allTargets{}, pumped: 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, c.chooser, carefulStudyStart("Vic Fontaine, One Night Only", "Grizzly Bears", "Hill Giant"))
			pumped := func() int {
				n := 0
				for _, id := range g.Permanents(0) {
					if o, ok := g.Object(id); ok && o.Keywords.Has(model.KeywordLifelink) {
						n++
					}
				}
				return n
			}
			power := func() int {
				total := 0
				for _, id := range g.Permanents(0) {
					o, _ := g.Object(id)
					total += o.Power
				}
				return total
			}
			before := power()

			mustCastFromHandAndResolve(t, g)

			if got := pumped(); got != c.pumped {
				t.Errorf("%d permanents with lifelink, want %d", got, c.pumped)
			}
			if got := power() - before; got != 2*c.pumped {
				t.Errorf("total power rose by %d, want %d", got, 2*c.pumped)
			}
			mustPassTo(t, g, 4, model.StepUpkeep)
			if got := pumped(); got != 0 {
				t.Errorf("%d permanents with lifelink on turn 4, want none", got)
			}
		})
	}
}

// fewestTargets chooses as few targets as it may.
type fewestTargets struct{}

func (fewestTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	chosen := make([]int, c.Least)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}
