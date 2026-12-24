package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

func TestGalvanizingTenorGoadsAsManyCreaturesAsOpponentsAttacked(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Galvanizing Tenor")
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	}
	g := mustGameChoosingAt(t, allTargets{}, s)
	mustAttackBoth(t, g)

	var goaded int
	for _, id := range append(g.Permanents(0), g.Permanents(1)...) {
		if g.IsGoaded(id) {
			goaded++
		}
	}
	if goaded != 2 {
		t.Errorf("goaded creatures = %d, want 2", goaded)
	}
}
