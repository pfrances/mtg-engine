package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSludgeMonsterChangesOnlyTheCreaturesWithSlimeCounters checks "Non-Horror creatures with slime counters on them lose all abilities and have base power and toughness
// 2/2." (122.1): not a creature with no counter, nor one with a counter of another kind.
func TestSludgeMonsterChangesOnlyTheCreaturesWithSlimeCounters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil,
		engine.Permanent{Card: "Sludge Monster"},
		engine.Permanent{Card: "Serra Angel", Counters: model.CountersOf(model.CounterKindSlime, 1)},
		engine.Permanent{Card: "Hill Giant", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)},
		engine.Permanent{Card: "Craw Giant"},
	))

	angel := mustPermanentNamed(t, g, 0, "Serra Angel")
	if got := [2]int{angel.Power, angel.Toughness}; got != [2]int{2, 2} || angel.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Serra Angel with a slime counter is %v, flying %t, want [2 2] and no flying", got, angel.Keywords.Has(model.KeywordFlying))
	}
	if got := mustPermanentNamed(t, g, 0, "Hill Giant").Power; got != 4 {
		t.Errorf("Hill Giant with a +1/+1 counter has power %d, want 4", got)
	}
	giant := mustPermanentNamed(t, g, 0, "Craw Giant")
	if got := [2]int{giant.Power, giant.Toughness}; got != [2]int{6, 4} || !giant.Keywords.Has(model.KeywordTrample) {
		t.Errorf("Craw Giant with no counter is %v, trample %t, want [6 4] and trample", got, giant.Keywords.Has(model.KeywordTrample))
	}
}
