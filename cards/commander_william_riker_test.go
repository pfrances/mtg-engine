package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCommanderWilliamRikerHasYouAndTargetOpponentEachDrawTwo checks "{1}, {T}: You and target opponent each draw two cards.".
func TestCommanderWilliamRikerHasYouAndTargetOpponentEachDrawTwo(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: permanentsNamed("Commander William Riker", "Island"),
	})
	riker := mustPermanentNamed(t, g, 0, "Commander William Riker")

	if err := g.ActivateAbility(0, riker.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(2)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Commander William Riker) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := [3]int{len(g.Hand(0)), len(g.Hand(1)), len(g.Hand(2))}, [3]int{2, 0, 2}; got != want {
		t.Errorf("cards in hand = %v, want %v", got, want)
	}
}
