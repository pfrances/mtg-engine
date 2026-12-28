package sim_test

import (
	"errors"
	"testing"

	"mtg-engine/sim"
)

// TestStatsAddKeepsTheFirstRefusalOfEachKind checks that a sum of Stats keeps the first refusals of the first game that has them, kind by kind (#521).
func TestStatsAddKeepsTheFirstRefusalOfEachKind(t *testing.T) {
	t.Parallel()

	cast, attack, block, later := errors.New("a cast"), errors.New("an attack"), errors.New("a block"), errors.New("a later one")
	var total sim.Stats
	for _, s := range []sim.Stats{
		{},
		{FirstRefusal: cast, FirstRefusedAttack: attack, FirstRefusedBlock: block},
		{FirstRefusal: later, FirstRefusedAttack: later, FirstRefusedBlock: later},
	} {
		total.Add(s)
	}

	if !errors.Is(total.FirstRefusal, cast) || !errors.Is(total.FirstRefusedAttack, attack) || !errors.Is(total.FirstRefusedBlock, block) {
		t.Errorf("first refusals = %v, %v, %v; want %v, %v, %v", total.FirstRefusal, total.FirstRefusedAttack, total.FirstRefusedBlock, cast, attack, block)
	}
}
