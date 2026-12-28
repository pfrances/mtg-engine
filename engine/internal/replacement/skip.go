package replacement

import "mtg-engine/model"

// stepSkipping is what asking whether a step is skipped asks.
type stepSkipping interface {
	eventReading
	replacing
}

// SkipsStep reports whether the player skips the step that would begin, as a replacement effect has them (500.11, 614.1b, 614.10).
func SkipsStep(g stepSkipping, s model.Step, p model.PlayerID) bool {
	return Event(g, model.ProposedStep{Step: s, Player: p}).Skipped
}
