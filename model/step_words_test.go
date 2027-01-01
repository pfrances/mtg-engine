package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule500_1_EachStepIsInItsPhaseAndTwoOfThePhasesAreMain checks 500.1, 505.1, 505.2: the beginning, combat and ending phases are broken down into steps,
// each main phase has none, and the main phases are the precombat and postcombat ones.
func TestRule500_1_EachStepIsInItsPhaseAndTwoOfThePhasesAreMain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		step  model.Step
		phase model.Phase
		main  bool
	}{
		{step: model.StepUntap, phase: model.PhaseBeginning},
		{step: model.StepUpkeep, phase: model.PhaseBeginning},
		{step: model.StepDraw, phase: model.PhaseBeginning},
		{step: model.StepPrecombatMain, phase: model.PhasePrecombatMain, main: true},
		{step: model.StepBeginningOfCombat, phase: model.PhaseCombat},
		{step: model.StepDeclareAttackers, phase: model.PhaseCombat},
		{step: model.StepDeclareBlockers, phase: model.PhaseCombat},
		{step: model.StepCombatDamage, phase: model.PhaseCombat},
		{step: model.StepEndOfCombat, phase: model.PhaseCombat},
		{step: model.StepPostcombatMain, phase: model.PhasePostcombatMain, main: true},
		{step: model.StepEnd, phase: model.PhaseEnding},
		{step: model.StepCleanup, phase: model.PhaseEnding},
	}
	for _, tc := range tests {
		if got := tc.step.Phase(); got != tc.phase {
			t.Errorf("%v.Phase() = %v, want %v", tc.step, got, tc.phase)
		}
		if got := tc.step.IsMain(); got != tc.main {
			t.Errorf("%v.IsMain() = %t, want %t", tc.step, got, tc.main)
		}
	}
}
