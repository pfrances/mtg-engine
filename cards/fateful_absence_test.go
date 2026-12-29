package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFatefulAbsenceDestroysAndItsControllerInvestigates checks "Destroy target creature or planeswalker. Its controller investigates.": the opponent gets the Clue,
// though the creature is indestructible.
func TestFatefulAbsenceDestroysAndItsControllerInvestigates(t *testing.T) {
	t.Parallel()

	for creature, destroyed := range map[string]bool{"Grizzly Bears": true, "Darksteel Myr": false} {
		t.Run(creature, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence"}}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: creature, Owner: 1, EnteredUnder: 1}, {Card: "Plains"}, {Card: "Plains"}},
			})

			mustCastAt(t, g, g.Permanents(1)[0])

			if got := countNamed(g, 1, creature) == 0; got != destroyed {
				t.Errorf("%s destroyed = %t, want %t", creature, got, destroyed)
			}
			if mine, theirs := countNamed(g, 0, "Clue Token"), countNamed(g, 1, "Clue Token"); mine != 0 || theirs != 1 {
				t.Errorf("Clue Tokens = %d and %d, want 0 and 1", mine, theirs)
			}
		})
	}
}
