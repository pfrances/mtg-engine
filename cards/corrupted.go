package cards

import (
	"slices"

	"mtg-engine/model"
)

// corrupted is "an opponent has three or more poison counters", the condition of the corrupted ability word (207.2c).
func corrupted(v model.View) bool {
	return slices.ContainsFunc(v.Opponents(), func(p model.PlayerID) bool { return v.PoisonCounters(p) >= 3 })
}
