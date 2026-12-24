package model

import "fmt"

// Step is a step of the turn, or a phase that has no steps (rule 500).
// The constants are declared in turn order, and the engine relies on that order to move from one step to the next.
type Step int

const (
	StepUntap Step = iota + 1
	StepUpkeep
	StepDraw
	StepPrecombatMain
	StepBeginningOfCombat
	StepDeclareAttackers
	StepDeclareBlockers
	StepCombatDamage
	StepEndOfCombat
	StepPostcombatMain
	StepEnd
	StepCleanup
)

func (s Step) String() string {
	switch s {
	case StepUntap:
		return "Untap"
	case StepUpkeep:
		return "Upkeep"
	case StepDraw:
		return "Draw"
	case StepPrecombatMain:
		return "PrecombatMain"
	case StepBeginningOfCombat:
		return "BeginningOfCombat"
	case StepDeclareAttackers:
		return "DeclareAttackers"
	case StepDeclareBlockers:
		return "DeclareBlockers"
	case StepCombatDamage:
		return "CombatDamage"
	case StepEndOfCombat:
		return "EndOfCombat"
	case StepPostcombatMain:
		return "PostcombatMain"
	case StepEnd:
		return "End"
	case StepCleanup:
		return "Cleanup"
	default:
		return fmt.Sprintf("Step(%d)", int(s))
	}
}

func (s Step) IsMain() bool { return s == StepPrecombatMain || s == StepPostcombatMain }

// Phase returns the phase the step is in, a main phase, which has no steps, being its own (505.2).
func (s Step) Phase() Phase {
	switch s {
	case StepUntap, StepUpkeep, StepDraw:
		return PhaseBeginning
	case StepPrecombatMain:
		return PhasePrecombatMain
	case StepBeginningOfCombat, StepDeclareAttackers, StepDeclareBlockers, StepCombatDamage, StepEndOfCombat:
		return PhaseCombat
	case StepPostcombatMain:
		return PhasePostcombatMain
	case StepEnd, StepCleanup:
		return PhaseEnding
	}
	return 0
}
