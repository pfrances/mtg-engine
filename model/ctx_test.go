package model_test

import (
	"fmt"

	"mtg-engine/model"
)

// recordingCtx resolves an ability of object 1, controlled by player 0. It records each action the instructions take.
type recordingCtx struct {
	model.Ctx

	actions []string
}

func (*recordingCtx) You() model.PlayerID        { return 0 }
func (*recordingCtx) Source() model.ObjectID     { return 1 }
func (*recordingCtx) InGame(model.PlayerID) bool { return true }

func (c *recordingCtx) Attach(attachment, to model.ObjectID) bool {
	c.actions = append(c.actions, fmt.Sprintf("attach %d to %d", attachment, to))
	return true
}

func (c *recordingCtx) Draw(n int, players ...model.PlayerID) []model.LeftZone {
	c.actions = append(c.actions, fmt.Sprintf("draw %d by %v", n, players))
	return nil
}
