package engine

import "mtg-engine/model"

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8).
type playersPort Game

func (g *playersPort) CantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) CantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}
