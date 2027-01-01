package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestAgeOfUltronChapters checks "I — For each opponent, destroy up to one target nonartifact creature that player controls.", "II — For each opponent, you
// create a 2/2 colorless Robot Villain artifact creature token." and "III — Artifact creatures you control gain deathtouch until end of turn. Put a +1/+1
// counter on each of them.".
func TestAgeOfUltronChapters(t *testing.T) {
	t.Parallel()

	s := threePlayers(with(append(theirs("Steel Hellkite", "Grizzly Bears"), engine.Permanent{Card: "Hill Giant", Owner: 2, EnteredUnder: 2}), "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Grizzly Bears")...)
	s.Players[0].Hand = []string{"Age of Ultron"}
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastFromHandAndResolve(t, g)

	mustPermanentNamed(t, g, 1, "Steel Hellkite")
	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := countNamed(g, 1, "Grizzly Bears") + countNamed(g, 2, "Hill Giant"); got != 0 {
		t.Errorf("their nonartifact creatures left after chapter I = %d, want 0", got)
	}

	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Robot Villain Token"); got != 2 {
		t.Errorf("Robot Villain tokens after chapter II = %d, want 2", got)
	}

	mustPassTo(t, g, 9, model.StepPrecombatMain)
	mustResolveStack(t, g)
	robot := mustPermanentNamed(t, g, 0, "Robot Villain Token")
	if !robot.Keywords.Has(model.KeywordDeathtouch) || robot.Counters.Of(model.CounterKindPlusOnePlusOne) != 1 {
		t.Errorf("Robot Villain has deathtouch %t and %d counters, want deathtouch and 1", robot.Keywords.Has(model.KeywordDeathtouch), robot.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
	wantCounters(t, g, "Grizzly Bears", 0)
	hellkite := mustPermanentNamed(t, g, 1, "Steel Hellkite")
	if hellkite.Keywords.Has(model.KeywordDeathtouch) || hellkite.Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Error("their artifact creature was given deathtouch or a counter, want yours alone")
	}
}

// TestAgeOfUltronMayDestroyNothing checks "up to one target".
func TestAgeOfUltronMayDestroyNothing(t *testing.T) {
	t.Parallel()

	// Each opponent has a creature, so that one target each could be chosen.
	theirCreatures := append(theirs("Grizzly Bears"), engine.Permanent{Card: "Hill Giant", Owner: 2, EnteredUnder: 2})
	s := threePlayers(with(theirCreatures, "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")...)
	s.Players[0].Hand = []string{"Age of Ultron"}
	g := mustGameChoosingAt(t, noTargets{}, s)

	mustCastFromHandAndResolve(t, g)

	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	mustPermanentNamed(t, g, 2, "Hill Giant")
}

// noTargets chooses no target where it may, and as [engine.DefaultChooser] does otherwise.
type noTargets struct{}

func (noTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		return nil, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
