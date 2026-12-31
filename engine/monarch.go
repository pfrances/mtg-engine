package engine

import "mtg-engine/model"

// Monarch returns the player who is the monarch (726.1); ok is false while there is none.
func (g *Game) Monarch() (p model.PlayerID, ok bool) { return g.monarch.Holder() }

func (v *view) Monarch() (p model.PlayerID, ok bool) { return v.g.Monarch() }

func (r *resolution) BecomeMonarch(p model.PlayerID) {
	if r.over {
		return
	}
	r.g.monarch.Become(&r.g.world, (*asks)(r.g), p)
}
