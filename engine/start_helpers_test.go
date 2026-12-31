package engine_test

import (
	"mtg-engine/engine"
	"mtg-engine/model"
)

// startAt returns a start at the step of player 0's third turn, with the permanents, between two players of 20 life with a library each.
func startAt(step model.Step, battlefield ...engine.Permanent) engine.Start {
	return engine.Start{Turn: 3, Active: 0, Step: step, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		{Life: 20, Library: engine.NewLibrary("Island", "Island")},
	}}
}

// startInMainPhase is [startAt] in the precombat main phase (505.1), where most tests of a rule begin.
func startInMainPhase(battlefield ...engine.Permanent) engine.Start {
	return startAt(model.StepPrecombatMain, battlefield...)
}
