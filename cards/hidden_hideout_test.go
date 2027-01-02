package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHiddenHideoutGivesLifelinkToACreatureYouControlWithACounter checks "{2}, {T}: Target creature you control with a counter on it gains lifelink until end of turn.".
func TestHiddenHideoutGivesLifelinkToACreatureYouControlWithACounter(t *testing.T) {
	t.Parallel()

	counter := model.CountersOf(model.CounterKindPlusOnePlusOne, 1)
	for _, tc := range []struct {
		name   string
		target engine.Permanent
		want   error
	}{
		{name: "yours_with_a_counter", target: engine.Permanent{Card: "Grizzly Bears", Counters: counter}},
		{name: "yours_without", target: engine.Permanent{Card: "Grizzly Bears"}, want: engine.ErrIllegalTarget},
		{name: "an_opponents_with_a_counter", target: engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Counters: counter}, want: engine.ErrIllegalTarget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Hidden Hideout", "Island", "Island"), tc.target)...))
			bears := mustPermanentNamed(t, g, tc.target.Owner, "Grizzly Bears").ID

			err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Hidden Hideout").ID, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}})
			if !errors.Is(err, tc.want) {
				t.Fatalf("ActivateAbility(0, Hidden Hideout) error = %v, want %v", err, tc.want)
			}
			if tc.want != nil {
				return
			}
			mustResolveStack(t, g)

			if !mustObject(t, g, bears).Keywords.Has(model.KeywordLifelink) {
				t.Errorf("Grizzly Bears has no lifelink")
			}
		})
	}
}
