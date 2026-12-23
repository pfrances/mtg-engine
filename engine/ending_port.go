package engine

import (
	"mtg-engine/engine/internal/leaving"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// endingPort is the game as the ways it ends, and a player concedes, ask it.
type endingPort Game

func (g *endingPort) CheckInGame(p model.PlayerID) error { return (*Game)(g).checkInGame(p) }
func (g *endingPort) LeaveGame(players []model.PlayerID) {
	leaving.Leave((*leavingPort)(g), players)
}
func (g *endingPort) EndIfDecided() bool { return g.outcome.Decide(g.players) }

func (g *endingPort) Win(p model.PlayerID)         { g.outcome.Win(p) }
func (g *endingPort) Draw()                        { g.outcome.Draw() }
func (g *endingPort) InGame(p model.PlayerID) bool { return g.players.InGame(p) }
func (g *endingPort) APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID {
	return g.players.APNAP(active, among)
}

func (g *endingPort) CantLoseGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantLoseGame]((*rulesPort)(g), p)
}
func (g *endingPort) CantWinGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantWinGame]((*rulesPort)(g), p)
}

func (g *endingPort) HasPriority(p model.PlayerID) bool {
	return g.turn.HasPriority((*turnPort)(g), p)
}
func (g *endingPort) PriorityHolderLeft() { g.turn.PriorityHolderLeft((*turnPort)(g)) }

func (g *endingPort) WithdrawDeclaration(p model.PlayerID) bool { return g.combat.Withdraw(p) }
func (g *endingPort) Active() model.PlayerID                    { return g.turn.Active() }
func (g *endingPort) GivePriority(p model.PlayerID)             { g.turn.GivePriority((*turnPort)(g), p) }
