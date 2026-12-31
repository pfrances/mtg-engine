package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const warMachine = "War Machine, Avenging Arsenal"

// TestWarMachineGivesAttackingModifiedCreaturesDoubleStrike checks "Flying" and "Whenever War Machine attacks, attacking modified creatures you control gain double
// strike until end of turn.": itself only if it is modified.
func TestWarMachineGivesAttackingModifiedCreaturesDoubleStrike(t *testing.T) {
	t.Parallel()

	for _, counters := range []int{0, 1} {
		perms := modifiedCreatures(warMachine)
		perms[0].Counters = model.Counters{}.With(model.CounterKindPlusOnePlusOne, counters)
		s := mainPhase(nil, perms...)
		s.Players[1].Life = 100
		g := mustGameAt(t, s)

		turnAttacking(t, g, []string{warMachine, "Grizzly Bears", "Hill Giant", "Mother of Runes", "Elvish Mystic", "Merfolk of the Pearl Trident"})

		for name, want := range map[string]bool{
			warMachine: counters > 0, "Grizzly Bears": true, "Hill Giant": true, "Mother of Runes": true,
			"Elvish Mystic": false, "Merfolk of the Pearl Trident": false, "Typhoid Rats": false,
		} {
			if got := mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordDoubleStrike); got != want {
				t.Errorf("War Machine with %d counters: %s has double strike = %t, want %t", counters, name, got, want)
			}
		}
		mustPassTo(t, g, 4, model.StepPrecombatMain)
		if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordDoubleStrike) {
			t.Error("Grizzly Bears still has double strike next turn")
		}
		if !mustPermanentNamed(t, g, 0, warMachine).Keywords.Has(model.KeywordFlying) {
			t.Error("War Machine doesn't fly")
		}
	}
}
