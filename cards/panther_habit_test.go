package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// panthersBears is player 0's main phase with a Panther Habit on their Grizzly Bears, beside a Hill Giant, and the cards in hand, with the mana of the lands.
func panthersBears(t *testing.T, hand []string, lands ...string) *engine.Game {
	t.Helper()

	g := mustGameAt(t, mainPhase(hand, permanentsNamed(append([]string{"Panther Habit", "Grizzly Bears", "Hill Giant", "Forest", "Forest"}, lands...)...)...))
	mustActivateAndResolve(t, g, "Panther Habit", 1, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	return g
}

// TestPantherHabitPreventsTheDamageAndPutsThatManyCounters checks "If equipped creature would be dealt damage, prevent that damage and put that many +1/+1
// counters on it." and "Equip {2}".
func TestPantherHabitPreventsTheDamageAndPutsThatManyCounters(t *testing.T) {
	t.Parallel()

	g := panthersBears(t, []string{"Lightning Bolt"}, "Mountain")

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 3 || bears.Damage != 0 {
		t.Errorf("Bears have %d +1/+1 counters and %d damage, want 3 and 0", got, bears.Damage)
	}
}

// TestPantherHabitProtectsOnlyTheEquippedCreature checks "equipped creature": another one of the same player is dealt the damage.
func TestPantherHabitProtectsOnlyTheEquippedCreature(t *testing.T) {
	t.Parallel()

	g := panthersBears(t, []string{"Lightning Bolt"}, "Mountain")

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID))
	mustResolveStack(t, g)

	if n := countNamed(g, 0, "Hill Giant"); n != 0 {
		t.Errorf("Hill Giant is on the battlefield %d times, want it destroyed by the Bolt", n)
	}
	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Bears have %d +1/+1 counters, want 0", got)
	}
}

// TestPantherHabitPutsNoCounterForDamageThatCantBePrevented checks 615.12: the additional effect takes place, with no damage prevented.
func TestPantherHabitPutsNoCounterForDamageThatCantBePrevented(t *testing.T) {
	t.Parallel()

	g := panthersBears(t, []string{"Bonecrusher Giant", "Lightning Bolt"}, "Mountain", "Mountain", "Mountain")

	stomp := engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)}}}
	if err := g.CastSpell(0, mustInHand(t, g, "Bonecrusher Giant"), stomp); err != nil {
		t.Fatalf("CastSpell(0, Stomp) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if n := countNamed(g, 0, "Grizzly Bears"); n != 0 {
		t.Errorf("Grizzly Bears is on the battlefield %d times, want it destroyed by Stomp", n)
	}
}

// TestPantherHabitPutsTheCountersOnceForDamageDealtAtOnce: the two Hill Giants that block deal their damage at once, and the additional effect takes place once,
// with all that was prevented (615.5, as 615.13 has a prevention effect applied to simultaneous damage), so that Conclave Mentor adds one counter, not two.
func TestPantherHabitPutsTheCountersOnceForDamageDealtAtOnce(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		blockers []string
		want     int
	}{
		{"one blocker", []string{"Hill Giant"}, 4},
		{"two blockers", []string{"Hill Giant", "Hill Giant"}, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mine := permanentsNamed("Panther Habit", "Grizzly Bears", "Conclave Mentor", "Forest", "Forest")
			g := mustGameAt(t, mainPhase(nil, append(mine, opponents(tc.blockers...)...)...))
			bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
			mustActivateAndResolve(t, g, "Panther Habit", 1, model.TargetObject(bears))
			mustPassToBlocks(t, g, "Grizzly Bears")
			var blocks []model.Block
			for _, id := range g.Permanents(1) {
				blocks = append(blocks, model.Block{Blocker: id, Attacker: bears})
			}
			mustDeclareBlockers(t, g, blocks...)

			mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)

			if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.want {
				t.Errorf("Bears have %d +1/+1 counters, want %d", got, tc.want)
			}
		})
	}
}
