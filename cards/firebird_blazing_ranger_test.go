package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestFirebirdRaisesTheOtherAttackersByItsPower checks "Whenever Firebird attacks, other attacking creatures get +X/+0 until end of turn, where X is
// Firebird's power.": not Firebird, nor a creature that stays back.
func TestFirebirdRaisesTheOtherAttackersByItsPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(nil, "Firebird, Blazing Ranger", "Grizzly Bears", "Hill Giant")...))

	mustAttackWith(t, g, []string{"Firebird, Blazing Ranger", "Grizzly Bears"}, []model.PlayerID{1, 1})
	mustResolveStack(t, g)

	for name, want := range map[string][2]int{"Firebird, Blazing Ranger": {1, 3}, "Grizzly Bears": {3, 2}, "Hill Giant": {3, 3}} {
		if got := powerToughness(t, g, name); got != want {
			t.Errorf("%s is %v, want %v", name, got, want)
		}
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears is %v after the turn, want [2 2]", got)
	}
}

// TestFirebirdTakesNoPowerAwayWithNegativePower checks that X is zero when Firebird's power is negative (107.1b).
func TestFirebirdTakesNoPowerAwayWithNegativePower(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Firebird, Blazing Ranger", "Grizzly Bears")...)
	s.Battlefield[0].Counters = model.CountersOf(model.CounterKindMinusOneMinusOne, 2)
	g := mustGameAt(t, s)

	mustAttackWith(t, g, []string{"Firebird, Blazing Ranger", "Grizzly Bears"}, []model.PlayerID{1, 1})
	mustResolveStack(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears is %v, want [2 2]", got)
	}
}
