package model

import "fmt"

// Phase is a phase of the turn (500.1).
// The constants are declared in turn order, and the engine relies on that order to move from one phase to the next.
type Phase int

const (
	PhaseBeginning Phase = iota + 1
	PhasePrecombatMain
	PhaseCombat
	PhasePostcombatMain
	PhaseEnding
)

func (p Phase) String() string {
	switch p {
	case PhaseBeginning:
		return "Beginning"
	case PhasePrecombatMain:
		return "PrecombatMain"
	case PhaseCombat:
		return "Combat"
	case PhasePostcombatMain:
		return "PostcombatMain"
	case PhaseEnding:
		return "Ending"
	default:
		return fmt.Sprintf("Phase(%d)", int(p))
	}
}
