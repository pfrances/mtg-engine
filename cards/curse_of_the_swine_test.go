package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCurseOfTheSwineExilesXCreaturesForBoars checks "Exile X target creatures. For each creature exiled this way, its controller creates a 2/2 green Boar creature token.".
func TestCurseOfTheSwineExilesXCreaturesForBoars(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Curse of the Swine"}, with(opponents("Hill Giant"), "Grizzly Bears", "Island", "Island", "Island", "Island")...))
	targets := []model.Target{model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID), model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2, Targets: [][]model.Target{targets}}); err != nil {
		t.Fatalf("CastSpell(0, Curse of the Swine) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for p := range model.PlayerID(2) {
		if boar := mustPermanentNamed(t, g, p, "Boar Token"); boar.Power != 2 || boar.Toughness != 2 {
			t.Errorf("player %d's Boar is %d/%d, want 2/2", p, boar.Power, boar.Toughness)
		}
	}
}
