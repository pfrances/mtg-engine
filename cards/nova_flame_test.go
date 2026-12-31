package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNovaFlameGrowsYourCreatureAndBurnsTheOthers checks "Put X +1/+1 counters on target creature you control. It deals damage equal to its power to each other
// creature.": neither it nor a player is damaged.
func TestNovaFlameGrowsYourCreatureAndBurnsTheOthers(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Nova Flame"},
		append(theirs("Steel Hellkite", "Hill Giant"), permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Grizzly Bears", "Hill Giant")...)...))
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2, Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(0, Nova Flame) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	o := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := [2]int{o.Counters.Of(model.CounterKindPlusOnePlusOne), o.Damage}; got != [2]int{2, 0} {
		t.Errorf("counters and damage on your Bears = %v, want [2 0]", got)
	}
	if got := [2]int{countNamed(g, 0, "Hill Giant"), countNamed(g, 1, "Hill Giant")}; got != [2]int{0, 0} {
		t.Errorf("Hill Giants left = %v, want none", got)
	}
	if got := mustPermanentNamed(t, g, 1, "Steel Hellkite").Damage; got != 4 {
		t.Errorf("damage on the Hellkite = %d, want 4", got)
	}
	if got := lifeOfEach(g); got[0] != 20 || got[1] != 20 {
		t.Errorf("life totals = %v, want [20 20]", got)
	}
}

// TestNovaFlameTargetsOnlyACreatureYouControl checks "you control".
func TestNovaFlameTargetsOnlyACreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Nova Flame"}, append(theirs("Hill Giant"), lands("Mountain", 4)...)...))

	target := model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{target}}}); err == nil {
		t.Error("CastSpell targeting an opponent's creature returned no error")
	}
}
