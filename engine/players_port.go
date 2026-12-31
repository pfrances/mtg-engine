package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8) and the replacement effects (614.1), and tell it of the life gained (119.9) and lost (119.3).
type playersPort Game

func (g *playersPort) CantGainLife(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantGainLife]((*rulesPort)(g), p)
}

func (g *playersPort) CantLoseLife(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantLoseLife]((*rulesPort)(g), p)
}

func (g *playersPort) ReplaceLifeGain(e model.ProposedLifeGain) model.ProposedLifeGain {
	return replacement.LifeGain((*replacementPort)(g), e)
}

func (g *playersPort) ReplaceLifeLoss(e model.ProposedLifeLoss) model.ProposedLifeLoss {
	return replacement.LifeLoss((*replacementPort)(g), e)
}

func (g *playersPort) LifeChanged() { g.world.Layers.ChangedIfRead(layers.LifeTotals) }

func (g *playersPort) Record(e model.Event) { g.world.Record(e, (*asks)(g)) }
