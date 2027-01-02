package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFractureTargetsAnArtifactEnchantmentOrPlaneswalker checks "Destroy target artifact, enchantment, or planeswalker.".
func TestFractureTargetsAnArtifactEnchantmentOrPlaneswalker(t *testing.T) {
	t.Parallel()

	liliana := engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
	s := mainPhase([]string{"Fracture"}, append(permanentsNamed("Plains", "Swamp"), opponents("Hill Giant", "Sol Ring", "Bad Moon")...)...)
	s.Battlefield = append(s.Battlefield, liliana)
	g := mustGameAt(t, s)

	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Sol Ring", "Bad Moon", "Liliana, the Last Hope"}; !slices.Equal(got, want) {
		t.Fatalf("targets of Fracture = %q, want %q", got, want)
	}
	mustCast(t, g, "Fracture", model.TargetObject(g.Permanents(1)[1]))
	mustResolveStack(t, g)

	if countNamed(g, 1, "Sol Ring") != 0 {
		t.Errorf("Sol Ring wasn't destroyed")
	}
}
