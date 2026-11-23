package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// targetCreature is what a test-only spell targeting one creature targets.
func targetCreature() []engine.TargetSpec { return twoCreatures()[:1] }

// targetGetsMinusOne is the ability of a test-only spell: "Target creature gets -n/-n until end of turn".
func targetGetsMinusOne(n int) engine.Ability {
	return engine.Ability{
		Targets: targetCreature(),
		Effects: []engine.Effect{{Kind: engine.EffectKindModifyPT, Amount: engine.Fixed(n), PT: engine.PTChange{Power: -1, Toughness: -1}}},
	}
}

// TestRule613_4c_EffectModifiesTargetsPowerAndToughness checks 611.2a, 613.4c: a spell that gives its target creature -1/-1 until end of turn
// subtracts 1 from that creature's power and toughness once it has resolved, and from no other creature's.
func TestRule613_4c_EffectModifiesTargetsPowerAndToughness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	other := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastTestSpell(t, g, targetGetsMinusOne(1), giant)

	passAll(g)

	if got, want := [2]int{g.Power(giant), g.Toughness(giant)}, [2]int{2, 2}; got != want {
		t.Errorf("Power, Toughness of the targeted Hill Giant = %v, want %v", got, want)
	}
	if got, want := [2]int{g.Power(other), g.Toughness(other)}, [2]int{3, 3}; got != want {
		t.Errorf("Power, Toughness of the other Hill Giant = %v, want %v", got, want)
	}
}
