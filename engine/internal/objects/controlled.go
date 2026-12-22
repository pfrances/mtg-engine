package objects

import "mtg-engine/model"

// Controlled is a permanent with a player who controlled it, or, for a phased-out one, would have had it phase in under them.
type Controlled struct {
	id model.ObjectID
	by model.PlayerID
}

// ControlledOf is the permanent with the player.
func ControlledOf(id model.ObjectID, by model.PlayerID) Controlled { return Controlled{id: id, by: by} }

// ID returns the permanent.
func (c Controlled) ID() model.ObjectID { return c.id }

// By returns the player.
func (c Controlled) By() model.PlayerID { return c.by }
