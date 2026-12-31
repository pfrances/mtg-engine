package engine

import (
	"mtg-engine/engine/internal/priority"
	"mtg-engine/model"
)

func (g *asks) AfterResolving() { priority.AfterResolving(&g.world, g) }

func (g *asks) GivePriority(p model.PlayerID) { priority.Give(&g.world, g, p) }

func (g *asks) HasPriority(p model.PlayerID) bool { return priority.Has(&g.world, g, p) }

func (g *asks) PriorityHolderLeft() { priority.HolderLeft(&g.world, g) }

func (g *asks) RetainPriority() { (*Game)(g).retainPriority() }
