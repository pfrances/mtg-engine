package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestMartokPutsCountersOnAsManyCreaturesAsOpponentsAttacked(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Martok, Hero of the Empire")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Hill Giant"})
	// an opponent's creature, first among the creatures there are to target
	s.Battlefield = append([]engine.Permanent{{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}}, s.Battlefield...)
	g := mustGameChoosingAt(t, allTargets{}, s)
	mustAttackBoth(t, g)

	var countered int
	for _, id := range g.Permanents(0) {
		o, ok := g.Object(id)
		if !ok {
			t.Fatalf("Object(%d) = not found", id)
		}
		countered += o.Counters.Of(model.CounterKindPlusOnePlusOne)
	}
	if countered != 2 {
		t.Errorf("+1/+1 counters = %d, want 2 of the three creatures to have one", countered)
	}
}
