package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestDarksteelPlateKeepsItselfAndItsCreatureFromBeingDestroyed(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Join the Collective"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Darksteel Plate"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant"}},
	}
	for range 9 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)
	plate, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.ActivateAbility(0, plate, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Darksteel Plate) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustCastFromHandAndResolve(t, g)

	got := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Plains" })
	if want := []string{"Darksteel Plate", "Grizzly Bears", "Borg Token"}; !slices.Equal(got, want) {
		t.Errorf("nonland permanents of player 0 = %q, want %q: only the Giant was destroyed", got, want)
	}
}
