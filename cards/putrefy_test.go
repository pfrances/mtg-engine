package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestPutrefyDestroysAnArtifactOrCreature checks "Destroy target artifact or creature.".
func TestPutrefyDestroysAnArtifactOrCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Putrefy"}, append(permanentsNamed("Swamp", "Forest", "Forest"), opponents("Hill Giant", "Sol Ring", "Bad Moon")...)...))

	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Hill Giant", "Sol Ring"}; !slices.Equal(got, want) {
		t.Fatalf("targets of Putrefy = %q, want %q", got, want)
	}
	mustCast(t, g, "Putrefy", model.TargetObject(g.Permanents(1)[0]))
	mustResolveStack(t, g)

	if countNamed(g, 1, "Hill Giant") != 0 {
		t.Errorf("Hill Giant wasn't destroyed")
	}
}
