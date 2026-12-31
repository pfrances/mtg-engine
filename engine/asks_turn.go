package engine

import (
	"mtg-engine/model"
)

func (g *asks) AfterResolving() { g.world.Turn.AfterResolving((*turnPort)(g)) }

func (g *asks) GivePriority(p model.PlayerID) { g.world.Turn.GivePriority((*turnPort)(g), p) }
