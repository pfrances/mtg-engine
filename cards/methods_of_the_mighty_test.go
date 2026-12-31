package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// methodsStart is a start in which player 0 holds Methods of the Mighty, and player 1 has an artifact, a tapped creature and an untapped one.
func methodsStart() engine.Start {
	theirCreatures := theirs("Mind Stone", "Hill Giant", "Grizzly Bears")
	theirCreatures[1].Tapped = true
	return mainPhase([]string{"Methods of the Mighty"}, append(theirCreatures, permanentsNamed("Plains", "Plains", "Plains", "Plains", "Grizzly Bears")...)...)
}

// TestMethodsOfTheMightyDoesEachModeChosen checks "Choose one or more — Destroy target artifact. Destroy target tapped creature. Put a +1/+1 counter on each
// creature you control.".
func TestMethodsOfTheMightyDoesEachModeChosen(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, methodsStart())
	target := func(p model.PlayerID, name string) []model.Target {
		return []model.Target{model.TargetObject(mustPermanentNamed(t, g, p, name).ID)}
	}

	choices := engine.CastChoices{Modes: []int{0, 1, 2}, Targets: [][]model.Target{target(1, "Mind Stone"), target(1, "Hill Giant")}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Methods of the Mighty) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := [2]int{countNamed(g, 1, "Mind Stone"), countNamed(g, 1, "Hill Giant")}; got != [2]int{0, 0} {
		t.Errorf("the opponent's Mind Stones and Hill Giants = %v, want none", got)
	}
	got := [2]int{
		mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne),
		mustPermanentNamed(t, g, 1, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne),
	}
	if got != [2]int{1, 0} {
		t.Errorf("counters on your Bears and the opponent's = %v, want [1 0]", got)
	}
}

// TestMethodsOfTheMightyTargetsOnlyAnArtifactAndATappedCreature checks the targets of the first two modes.
func TestMethodsOfTheMightyTargetsOnlyAnArtifactAndATappedCreature(t *testing.T) {
	t.Parallel()

	for _, mode := range []int{0, 1} { // the Bears are no artifact, and are untapped
		g := mustGameAt(t, methodsStart())

		target := model.TargetObject(mustPermanentNamed(t, g, 1, "Grizzly Bears").ID)
		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{mode}, Targets: [][]model.Target{{target}}})

		if err == nil {
			t.Errorf("mode %d targeting the opponent's Grizzly Bears returned no error", mode)
		}
	}
}
