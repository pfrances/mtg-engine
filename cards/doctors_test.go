package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The Ninth Doctor, tapped as the turn before its controller's ends, untaps in their untap step: the ability that triggers on it goes on the stack in their upkeep
// (502.4, 503.1a), and the upkeep step it adds comes after that one (500.9), so Blood Tyrant's "at the beginning of your upkeep" triggers twice.
// Untapped already, it doesn't become untapped (603.2e), and Blood Tyrant untapping beside it isn't the Doctor doing so.
func TestTheNinthDoctorUntappingGivesAnAdditionalUpkeepStep(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		tapped bool
		other  bool // whether Blood Tyrant is tapped
		life   int  // player 1's, who loses 1 at each upkeep of Blood Tyrant's controller
	}{
		{name: "tapped", tapped: true, life: 18},
		{name: "untapped", life: 19},
		{name: "another_permanent_untaps", other: true, life: 19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 4, Active: 1, Step: model.StepEnd,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
					{Life: 20, Library: engine.NewLibrary("Island", "Island")},
				},
				Battlefield: []engine.Permanent{{Card: "The Ninth Doctor", Tapped: tc.tapped}, {Card: "Blood Tyrant", Tapped: tc.other}},
			})

			mustPassTo(t, g, 5, model.StepUpkeep)
			mustPassTo(t, g, 5, model.StepDraw)

			if got := mustPlayer(t, g, 1).Life; got != tc.life {
				t.Errorf("Player(1).Life at the draw step of turn 5 = %d, want %d", got, tc.life)
			}
		})
	}
}

// Aggravated Assault untaps the Doctor in a main phase, which isn't the untap step, so no step is added.
func TestTheNinthDoctorUntappedOutsideTheUntapStepAddsNoStep(t *testing.T) {
	t.Parallel()

	s := assaultStart(model.StepPrecombatMain)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "The Ninth Doctor", Tapped: true})
	g := mustGameAt(t, s)

	mustActivateAssault(t, g)

	if got := mustStepsOfTheRestOfTheTurn(t, g); slices.Contains(got, model.StepUpkeep) {
		t.Errorf("steps of the rest of the turn = %v, want no upkeep step", got)
	}
}
