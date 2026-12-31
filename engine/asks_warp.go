package engine

import "mtg-engine/model"

func (g *asks) WarpExile(permanent model.ObjectID) model.TriggeredAbility {
	return warpExile(permanent)
}
