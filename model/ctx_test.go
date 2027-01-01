package model_test

import (
	"fmt"

	"mtg-engine/model"
)

// recordingCtx resolves an ability of object 1, controlled by player 0, after paying what paid holds. It records each action the instructions take.
type recordingCtx struct {
	model.Ctx

	objects map[model.ObjectID]model.Object
	paid    []model.ObjectID
	pays    bool // whether a player asked to pay does

	actions []string
}

func (*recordingCtx) You() model.PlayerID          { return 0 }
func (*recordingCtx) Source() model.ObjectID       { return 1 }
func (*recordingCtx) SourceBecame() model.ObjectID { return 0 }
func (*recordingCtx) InGame(model.PlayerID) bool   { return true }
func (c *recordingCtx) Paid() []model.ObjectID     { return c.paid }
func (c *recordingCtx) Convoked() []model.ObjectID { return nil }

func (c *recordingCtx) Object(id model.ObjectID) model.Object { return c.objects[id] }

func (c *recordingCtx) Attach(attachment, to model.ObjectID) bool {
	c.actions = append(c.actions, fmt.Sprintf("attach %d to %d", attachment, to))
	return true
}

func (c *recordingCtx) Draw(n int, players ...model.PlayerID) []model.LeftZone {
	c.actions = append(c.actions, fmt.Sprintf("draw %d by %v", n, players))
	return nil
}

func (c *recordingCtx) PutCounters(kind model.CounterKind, n int, ids ...model.ObjectID) {
	c.actions = append(c.actions, fmt.Sprintf("put %d counters of kind %d on %v", n, kind, ids))
}

func (c *recordingCtx) MayPayMana(p model.PlayerID, cost model.ManaCost) bool {
	c.actions = append(c.actions, fmt.Sprintf("player %d may pay %d generic", p, cost.Generic))
	return c.pays
}

func (c *recordingCtx) MayPayLife(p model.PlayerID, n int) bool {
	c.actions = append(c.actions, fmt.Sprintf("player %d may pay %d life", p, n))
	return c.pays
}

func (c *recordingCtx) Counter(ids ...model.ObjectID) []model.LeftZone {
	c.actions = append(c.actions, fmt.Sprintf("counter %v", ids))
	return nil
}
