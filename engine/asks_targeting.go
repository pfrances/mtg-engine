package engine

import (
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

func (g *asks) IsLegalTarget(instance model.TargetInstance, t model.Target, v resolving.Sight, spell model.ObjectID) bool {
	return targeting.IsLegalTarget((*targetingPort)(g), instance, t, v, spell)
}

func (g *asks) AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	return targeting.AnnounceAsPut((*targetingPort)(g), id, a, p)
}
