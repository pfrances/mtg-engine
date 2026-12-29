package replacement

import "mtg-engine/model"

// SkipsStep reports whether the player skips the step that would begin, as a replacement effect has them (500.11, 614.1b, 614.10).
func SkipsStep(g replacingAlone, s model.Step, p model.PlayerID) bool {
	return Event(g, model.ProposedStep{Step: s, Player: p}).Skipped
}
