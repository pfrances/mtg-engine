package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

func (g *asks) UseUpFor(effect cardtext.EffectID, kept []model.ObjectID) {
	g.world.Effects.EndAt(&g.world, g, continuous.UsedUpFor(effect, kept))
}

func (g *asks) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.world.Effects.Create(&g.world, g, source, you, until, c)
}

func (g *asks) EndEffectsOfLeaving(p model.PlayerID) {
	g.world.Effects.EndAt(&g.world, g, continuous.LeftGame(p))
}

func (g *asks) ReduceShield(from cardtext.EffectID, n int) {
	g.world.Effects.ReduceShield(&g.world, g, from, n)
}

func (g *asks) BatchCloses() { g.world.Effects.BatchCloses(&g.world, g) }

func (g *asks) CopyUntil(id model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face) {
	g.world.Effects.Copy(&g.world, g, id, you, until, values, id)
}

func (g *asks) UseUp(effect cardtext.EffectID) {
	g.world.Effects.EndAt(&g.world, g, continuous.UsedUp(effect))
}

func (g *asks) EndEffectsAt(m continuous.Moment) { g.world.Effects.EndAt(&g.world, g, m) }
