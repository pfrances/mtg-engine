package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestSkullclampDrawsTwoCardsWhenTheCreatureItShrinksDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Plains", "Plains", "Plains")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Skullclamp"}, {Card: "Mother of Runes"}, {Card: "Forest"}},
	})
	clamp, mother := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.ActivateAbility(0, clamp, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mother)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Skullclamp) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Mother of Runes"}) {
		t.Errorf("Graveyard(0) = %q, want Mother of Runes, a 2/0", got)
	}
	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}

func TestSkullclampDrawsNothingForTheOtherCreaturesThatDie(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Join the Collective"}, Library: engine.NewLibrary("Plains", "Plains", "Plains", "Plains")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Skullclamp"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant"}},
	}
	for range 8 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)
	clamp, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	if err := g.ActivateAbility(0, clamp, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Skullclamp) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustCastFromHandAndResolve(t, g)

	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d: two cards for the Bears, none for the Giant", got, want)
	}
}
