package engine

// IsPhasedOut reports whether the permanent is phased out (702.26b, 110.5); false for an object that isn't on the battlefield and for an ID no object has had,
// and for a phased-out permanent that has ceased to exist, as when its owner left the game (702.26k), which [Game.Object] reads as it last was, phased out.
func (g *Game) IsPhasedOut(id ObjectID) bool {
	return g.phasing.isPhasedOut((*phasingPort)(g), id)
}

// PhaseOut has the permanents among the objects phase out at once (702.26b); see [phasing.phaseOut].
func (r *resolution) PhaseOut(ids ...ObjectID) { r.g.phasing.phaseOut((*phasingPort)(r.g), ids) }
