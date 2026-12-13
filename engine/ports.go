package engine

import "mtg-engine/model"

// A port is the game as one of its mechanics asks it: each method makes one call, with no branch, loop or write, as a rule belongs to a mechanic (docs/engine.md).

// playersPort is the game as its players ask it ([playersGame]).
type playersPort Game

func (g *playersPort) cantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) cantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}
