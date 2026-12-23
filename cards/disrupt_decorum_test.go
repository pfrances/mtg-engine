package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestDisruptDecorumGoadsTheCreaturesItsControllerDoesntControl(t *testing.T) {
	t.Parallel()

	s := searchStart("Disrupt Decorum", "Island")
	s.Battlefield = []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}}
	for range 4 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
	}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	if mine, theirs := g.Permanents(0)[0], g.Permanents(1)[0]; g.IsGoaded(mine) || !g.IsGoaded(theirs) {
		t.Errorf("IsGoaded(Grizzly Bears of player 0), IsGoaded(of player 1) = %t, %t, want false, true", g.IsGoaded(mine), g.IsGoaded(theirs))
	}
}
