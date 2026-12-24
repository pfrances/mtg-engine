package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestJoinTheCollectiveCreatesABorgForEachNonartifactCreatureItDestroys(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Join the Collective"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Command Subadjunct"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, {Card: "Darksteel Myr", Owner: 1, EnteredUnder: 1},
		},
	}
	for range 7 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	creatures := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Plains" })
	if want := []string{"Borg Token", "Borg Token"}; !slices.Equal(creatures, want) {
		t.Errorf("creatures of player 0 = %q, want %q: one for each of the Bears and the Giant", creatures, want)
	}
}
