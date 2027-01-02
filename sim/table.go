package sim

import (
	"mtg-engine/engine"
	"mtg-engine/model"
)

// table is the game as the agent holds it: its acts and each player's view, and none of its reads, so that the agent decides from what its player may see (#113).
type table interface {
	ViewOf(p model.PlayerID) engine.PlayerView
	PassPriority(p model.PlayerID) error
	DeclareAttackers(p model.PlayerID, attacks []model.Attack) error
	DeclareBlockers(p model.PlayerID, blocks []model.Block) error
	Perform(p model.PlayerID, a engine.Action) error
	SetChooser(c engine.Chooser) engine.Chooser
}
