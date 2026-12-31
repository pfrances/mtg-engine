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
func (g *endingPort) EndIfDecided() bool { return g.outcome.Decide(g.world.Players) }

func (g *endingPort) Win(p model.PlayerID)         { g.outcome.Win(p) }
func (g *endingPort) Draw()                        { g.outcome.Draw() }
func (g *endingPort) InGame(p model.PlayerID) bool { return g.world.InGame(p) }
func (g *endingPort) APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID {
	return g.world.Players.APNAP(active, among)
}

func (g *endingPort) CantLoseGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantLoseGame]((*rulesPort)(g), p)
}
func (g *endingPort) CantWinGame(p model.PlayerID) bool {
	return rules.AppliesTo[model.CantWinGame]((*rulesPort)(g), p)
}

func (g *endingPort) HasPriority(p model.PlayerID) bool {
	return g.world.Turn.HasPriority((*turnPort)(g), p)
}
func (g *endingPort) PriorityHolderLeft() { g.world.Turn.PriorityHolderLeft((*turnPort)(g)) }

func (g *endingPort) WithdrawDeclaration(p model.PlayerID) bool {
	return g.combat.Withdraw((*combatPort)(g), p)
}
func (g *endingPort) Active() model.PlayerID        { return g.world.Turn.Active() }
func (g *endingPort) GivePriority(p model.PlayerID) { g.world.Turn.GivePriority((*turnPort)(g), p) }
