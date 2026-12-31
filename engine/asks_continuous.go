package engine

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

func (g *asks) UseUpFor(effect cardtext.EffectID, kept []model.ObjectID) {
	g.world.Effects.EndAt((*effectsPort)(g), continuous.UsedUpFor(effect, kept))
}

func (g *asks) CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	g.world.Effects.Create((*effectsPort)(g), source, you, until, c)
}

func (g *asks) EndEffectsOfLeaving(p model.PlayerID) {
	g.world.Effects.EndAt((*effectsPort)(g), continuous.LeftGame(p))
}

func (g *asks) ReduceShield(from cardtext.EffectID, n int) {
	g.world.Effects.ReduceShield((*effectsPort)(g), from, n)
}

func (g *asks) BatchCloses() { g.world.Effects.BatchCloses((*effectsPort)(g)) }

func (g *asks) CopyUntil(id model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face) {
	g.world.Effects.Copy((*effectsPort)(g), id, you, until, values, id)
}
