package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestStratagemEmulatorLeavesAsManyBorgsAsItsPowerWhenItDies(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Join the Collective"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Stratagem Emulator", Counters: model.Counters{}.With(model.CounterKindPlusOnePlusOne, 1)}},
	}
	for range 7 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	got := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Plains" })
	if want := []string{"Borg Token", "Borg Token", "Borg Token"}; !slices.Equal(got, want) {
		t.Errorf("creatures of player 0 = %q, want %q: its power as it died", got, want)
	}
}
