package engine

import (
	"mtg-engine/model"
)

func (g *asks) AfterResolving() { g.world.Turn.AfterResolving((*turnPort)(g)) }

func (g *asks) GivePriority(p model.PlayerID) { g.world.Turn.GivePriority((*turnPort)(g), p) }

func (g *asks) HasPriority(p model.PlayerID) bool { return g.world.Turn.HasPriority((*turnPort)(g), p) }

func (g *asks) PriorityHolderLeft() { g.world.Turn.PriorityHolderLeft((*turnPort)(g)) }

func (g *asks) RetainPriority() { (*Game)(g).retainPriority() }
