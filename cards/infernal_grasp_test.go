package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestInfernalGraspDestroysTheCreatureAndYouLoseTwoLife checks "Destroy target creature. You lose 2 life.".
func TestInfernalGraspDestroysTheCreatureAndYouLoseTwoLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Infernal Grasp"}, append(lands("Swamp", 2), opponents("Hill Giant")...)...))

	mustCast(t, g, "Infernal Grasp", model.TargetObject(g.Permanents(1)[0]))
	mustResolveStack(t, g)

	if countNamed(g, 1, "Hill Giant") != 0 {
		t.Errorf("Hill Giant wasn't destroyed")
	}
	if got := mustPlayer(t, g, 0).Life; got != 18 {
		t.Errorf("Player(0).Life = %d, want 18", got)
	}
}
