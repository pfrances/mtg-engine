package engine

import (
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/model"
)

// endingPort is the game as the ways it ends, and a player concedes, ask it.
type endingPort Game

func (g *endingPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *endingPort) LeaveGame(players []model.PlayerID) {
	leaving.Leave((*leavingPort)(g), players)
}
func (g *endingPort) EndIfDecided() bool { return g.outcome.Decide(g.players) }

func (g *endingPort) HasPriority(p model.PlayerID) bool {
	return g.turn.HasPriority((*turnPort)(g), p)
}
func (g *endingPort) PriorityHolderLeft() { g.turn.PriorityHolderLeft((*turnPort)(g)) }

func (g *endingPort) WithdrawDeclaration(p model.PlayerID) bool { return g.combat.Withdraw(p) }
func (g *endingPort) Active() model.PlayerID                    { return g.turn.Active() }
func (g *endingPort) GivePriority(p model.PlayerID)             { g.turn.GivePriority((*turnPort)(g), p) }
