package spellcast

import (
	"errors"
	"fmt"
	"strings"

	"mtg-engine/model"
)

// ErrProhibited is returned when an effect prohibits the player from casting the spell (101.2, 601.3).
var ErrProhibited = errors.New("an effect prohibits casting this spell")

// Stage is a stage of casting a spell, in the order the engine checks them (601.2, 601.3).
type Stage int

const (
	// StagePermission is whether a permission allows casting the card from the zone it is in, the way it is cast, with its mana value
	// (601.2a-b, 601.3).
	StagePermission Stage = iota + 1
	// StageTiming is whether the player may cast the spell now (117.1a, 601.3b-c).
	StageTiming
	// StageProhibition is whether a rule prohibits casting the spell, with the values of X it could be cast with (305.9, 601.3, 601.3a).
	StageProhibition
	// StageCost is its total cost, with the value of X chosen (107.3, 601.2f).
	StageCost
	// StagePayment is whether the player can pay that cost (601.2g-h).
	StagePayment
)

func (s Stage) String() string {
	switch s {
	case StagePermission:
		return "permission"
	case StageTiming:
		return "timing"
	case StageProhibition:
		return "prohibition"
	case StageCost:
		return "cost"
	case StagePayment:
		return "payment"
	default:
		return fmt.Sprintf("Stage(%d)", int(s))
	}
}

// Error is why a player can't cast a spell, and the stage of casting it failed at. Err is the reason: a sentinel such as [ErrProhibited]
// or one of the engine's, or a [*ProhibitedError], which [errors.Is] and [errors.AsType] reach through it.
// An activated ability is refused with one too when its cost can't be paid, at the stages of a spell's cost and payment (602.2b).
type Error struct {
	Stage Stage
	Err   error
}

func (e *Error) Error() string { return e.Stage.String() + ": " + e.Err.Error() }

// Unwrap returns the reason.
func (e *Error) Unwrap() error { return e.Err }

// ProhibitedError is [ErrProhibited] with the rules that prohibit casting the spell.
type ProhibitedError struct {
	By []Prohibition
}

// Prohibition is a rule that prohibits casting a spell: the object it comes from, 0 for the rules of the game, and its text.
type Prohibition struct {
	Source model.ObjectID
	Text   string
}

func (e *ProhibitedError) Error() string {
	texts := make([]string, len(e.By))
	for i, r := range e.By {
		texts[i] = r.Text
	}
	return "prohibited: " + strings.Join(texts, "; ")
}

// Is makes a ProhibitedError match [ErrProhibited].
func (e *ProhibitedError) Is(target error) bool { return target == ErrProhibited }
