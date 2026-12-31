package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestBedevilTargetsAnArtifactCreatureOrPlaneswalker checks "Destroy target artifact, creature, or planeswalker.".
func TestBedevilTargetsAnArtifactCreatureOrPlaneswalker(t *testing.T) {
	t.Parallel()

	theirs := opponents("Sol Ring", "Hill Giant", "Propaganda", "Jace, Multiverse Architect")
	theirs[3].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	g := mustGameAt(t, mainPhase([]string{"Bedevil"}, append(append(lands("Swamp", 3), lands("Mountain", 1)...), theirs...)...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)
	if want := []string{"Hill Giant", "Jace, Multiverse Architect", "Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Bedevil can target %q, want %q", got, want)
	}
}
