package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

func (g *asks) IsLegalTarget(instance model.TargetInstance, t model.Target, v resolving.Sight, spell model.ObjectID) bool {
	return targeting.IsLegalTarget(&g.world, instance, t, v, spell)
}

func (g *asks) AnnounceAsPut(id model.ObjectID, a model.Announcement, p model.PlayerID) bool {
	return targeting.AnnounceAsPut(&g.world, g, id, a, p)
}

func (g *asks) AnnounceTargets(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error) {
	return targeting.Announce(&g.world, g, id, as, ability, x, modes, targets, division, p)
}

func (g *asks) TargetOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options {
	return targeting.Options(&g.world, g, a, source, as, you, x)
}

func (g *asks) ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool) {
	return targeting.ChooseAnnounced(g, id, o, p)
}

func (g *asks) RecordTargeted(id model.ObjectID) {
	targeting.RecordTargeted(&g.world, g, id)
}

func (g *asks) SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	targeting.SetChoices(&g.world, g, id, modes, targets, division)
}
