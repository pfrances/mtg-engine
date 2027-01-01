package rules

import (
	"fmt"

	"mtg-engine/model"
)

// labeled is what naming an object in an error asks: whether the game has it, and its name (201).
type labeled interface {
	Exists(id model.ObjectID) bool
	Name(id model.ObjectID) string
}

// Label returns how an error names the object: by its name, or by its ID if there is no such object.
func Label(g labeled, id model.ObjectID) string {
	if !g.Exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.Name(id)
}

// lifeTotals is what reading the life total of a player asks (119.1).
type lifeTotals interface {
	Life(p model.PlayerID) int
}

// PayableLife returns the most life player p can pay (119.4): their life total, or none if a rule in force says they can't lose life,
// as paying life is losing it (119.8); 0 life can always be paid (118.3b, 119.4b), also by a player below 0.
func PayableLife(g inForceReading, totals lifeTotals, p model.PlayerID) int {
	if AppliesTo[model.CantLoseLife](g, p) {
		return 0
	}
	return max(totals.Life(p), 0)
}
