package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLethalSchemeEachCreatureThatConvokedItConnives checks "Convoke", "Destroy target creature or planeswalker. Each creature that convoked this spell connives."
// (702.51a, 702.51c): two of the three Grizzly Bears pay the {2}, and they alone connive, each discarding a creature card for a +1/+1 counter.
func TestLethalSchemeEachCreatureThatConvokedItConnives(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, lethalSchemeStart("Swamp", "Swamp", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears"))

	mustCastAtCreatureAndResolve(t, g)

	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("len(Permanents(1)) = %d, want 0: the target is destroyed", got)
	}
	var counters []int
	for _, id := range g.Permanents(0)[2:] {
		o, _ := g.Object(id)
		counters = append(counters, o.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
	if want := []int{1, 1, 0}; !slices.Equal(counters, want) {
		t.Errorf("+1/+1 counters on the Bears = %v, want %v", counters, want)
	}
}

// TestLethalSchemeCopyHasTheConvokersOfTheOriginalConnive checks "If an effect of the copy refers to objects used to pay its costs, it uses the objects used to pay
// the costs of the original spell" (702.51c, 707.10): the copy Cosmic Crucible makes destroys the target and has both Bears connive, and the spell then has no legal
// target (608.2b).
func TestLethalSchemeCopyHasTheConvokersOfTheOriginalConnive(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, lethalSchemeStart("Swamp", "Swamp", "Grizzly Bears", "Grizzly Bears", "Cosmic Crucible"))

	mustCastAtCreatureAndResolve(t, g)

	if got := countersOnNamed(g, 0, "Grizzly Bears", model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("+1/+1 counters on the Bears = %d, want 2", got)
	}
	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("len(Permanents(1)) = %d, want 0: the copy destroyed the target", got)
	}
}

// lethalSchemeStart is player 0's main phase with Lethal Scheme in hand and the permanents, a library of creature cards, and a creature for the opponent.
func lethalSchemeStart(permanents ...string) engine.Start {
	s := mainPhase([]string{"Lethal Scheme"}, permanentsNamed(permanents...)...)
	s.Players[0].Library = engine.NewLibrary("Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1})
	return s
}

// mustCastAtCreatureAndResolve has player 0 cast the first card of their hand at the opponent's first permanent, and everyone pass until the stack is empty.
func mustCastAtCreatureAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	target := model.TargetObject(g.Permanents(1)[0])
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{target}}}); err != nil {
		t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}
