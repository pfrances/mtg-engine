package payment

import (
	"errors"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
)

// Refused returns err, why a player can't pay the total cost of what they cast or activate, as a [spellcast.Error] at the stage it is refused at:
// the cost for a value of X it doesn't have (107.3), the payment for the rest (601.2g-h, 602.2b).
func Refused(err error) error {
	stage := spellcast.StagePayment
	if errors.Is(err, rules.ErrIllegalX) {
		stage = spellcast.StageCost
	}
	return &spellcast.Error{Stage: stage, Err: err}
}
