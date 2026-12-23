// Package ending has a player concede the game (104.3a), and spells and abilities have players win or lose it, or make it a draw (104.2b, 104.3e, 104.4c).
// It keeps nothing: who is in the game and how it ends are the players'. It asks the game for each thing that is another's, through the interfaces it declares.
package ending

import (
	"slices"

	"mtg-engine/model"
)

// leaving is how players leave the game, and the game ends once one player or none is left in it (800.4, 104.2a, 104.4a).
type leaving interface {
	LeaveGame(players []model.PlayerID) // at once (800.4a)
	EndIfDecided() bool                 // reports whether the game is over
}

// winning is what having a player win the game asks (104.2b).
type winning interface {
	Win(p model.PlayerID)
	InGame(p model.PlayerID) bool
	CantWinGame(p model.PlayerID) bool // a rule in force says so (101.2)
}

// drawing is how the game is made a draw (104.4c).
type drawing interface {
	Draw()
}

// losing is what having players lose the game asks.
type losing interface {
	leaving
	APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID // those still in the game
	Active() model.PlayerID
	CantLoseGame(p model.PlayerID) bool // a rule in force says so (101.2)
}

// priorityHolding is what telling and passing the priority of a player who leaves asks (800.4a).
type priorityHolding interface {
	HasPriority(p model.PlayerID) bool
	PriorityHolderLeft() // it passes to the next player, or what every other player passed on happens
}

// declaring is what dropping the declaration a player who leaves owed asks (508.1, 509.1).
type declaring interface {
	WithdrawDeclaration(p model.PlayerID) (lastAwaited bool)
	Active() model.PlayerID
	GivePriority(p model.PlayerID)
}

// conceding is what a concession asks.
type conceding interface {
	CheckInGame(p model.PlayerID) error
	leaving
	priorityHolding
	declaring
}

// Concede has player p concede: they leave the game immediately and lose it (104.3a), whatever any effect says (101.1), then the game goes on without them:
// a declaration of attackers or blockers it waited on them for is dropped, and their priority, if they had it, passes (800.4a).
// It returns the refusal of CheckInGame for a player who isn't in a game that goes on.
func Concede(g conceding, p model.PlayerID) error {
	if err := g.CheckInGame(p); err != nil {
		return err
	}
	hadPriority := g.HasPriority(p)
	g.LeaveGame([]model.PlayerID{p})
	g.EndIfDecided() // 104.2a: here, as the game may wait on p for nothing; once it is over, what follows does nothing (104.1)
	switch {
	case g.WithdrawDeclaration(p):
		g.GivePriority(g.Active()) // 508.2, 509.2
	case hadPriority:
		g.PriorityHolderLeft()
	}
	return nil
}

// Win has player p win the game, which ends it at once (104.1, 104.2b), unless a rule says they can't (101.2); a player who has left the game wins nothing (800.4a).
func Win(g winning, p model.PlayerID) {
	if g.InGame(p) && !g.CantWinGame(p) {
		g.Win(p)
	}
}

// Lose has the players lose the game, all at once (104.3e): each leaves it (104.5), and it ends if one player or none is left (104.2a, 104.4a).
// One who has left already, or named twice, loses once, and one a rule says can't lose stays (101.2).
func Lose(g losing, players ...model.PlayerID) {
	g.LeaveGame(slices.DeleteFunc(g.APNAP(g.Active(), players), g.CantLoseGame))
	g.EndIfDecided()
}

// Draw makes the game a draw (104.4c).
func Draw(g drawing) { g.Draw() }
