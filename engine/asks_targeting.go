package engine

import (
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

func (g *asks) AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	return targeting.AnnounceAsPut((*targetingPort)(g), id, a, p)
}
