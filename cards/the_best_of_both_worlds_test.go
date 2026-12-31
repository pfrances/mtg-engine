package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheBestOfBothWorldsReturnsTheBorgAssimilatedWithItToItsOwner checks its chapters: "Assimilate target nonartifact creature an opponent controls." gains control of
// it with a +1/+1 counter, as a Borg artifact creature (701.72a); "Artifact creatures you control get +2/+2 until end of turn."; and "Exile the Borg assimilated with
// this Saga, then return it to the battlefield under its owner's control.", which leaves Assimilation Assessor, a Borg it didn't assimilate (607.2a, 701.72c).
func TestTheBestOfBothWorldsReturnsTheBorgAssimilatedWithItToItsOwner(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island", "Island"}
	start := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"The Best of Both Worlds"}, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary(library...)},
		},
		Battlefield: []engine.Permanent{
			{Card: "Assimilation Assessor"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	}
	for _, land := range []string{"Plains", "Island", "Plains", "Plains", "Plains", "Plains"} {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: land})
	}
	g := mustGameAt(t, start)

	mustCastFromHandAndResolve(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("after chapter I, Grizzly Bears has %d +1/+1 counters, want 1", got)
	}
	if !bears.Types.Has(model.CardTypeArtifact) || !bears.Subtypes.Has("Borg") || bears.Subtypes.Len() != 1 {
		t.Errorf("after chapter I, Grizzly Bears has types %v and subtypes %v, want an artifact creature, Borg alone", bears.Types, slices.Collect(bears.Subtypes.All))
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Power; got != 5 {
		t.Errorf("after chapter II, Grizzly Bears has power %d, want 5", got)
	}

	mustPassTo(t, g, 7, model.StepPrecombatMain)
	mustResolveStack(t, g)

	returned := mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := returned.Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 || returned.Types.Has(model.CardTypeArtifact) {
		t.Errorf("after chapter III, Grizzly Bears has %d +1/+1 counters and types %v, want a new object", got, returned.Types)
	}
	mustPermanentNamed(t, g, 0, "Assimilation Assessor")
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want it empty", names(g, got))
	}
}
