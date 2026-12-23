// Package ending has a player concede the game (104.3a).
// It keeps nothing: who is in the game and how it ends are the players'. It asks the game for each thing that is another's, through the interfaces it declares.
package ending

import "mtg-engine/model"

// leaving is how players leave the game, and the game ends once one player or none is left in it (800.4, 104.2a, 104.4a).
type leaving interface {
	LeaveGame(players []model.PlayerID) // at once (800.4a)
	EndIfDecided() bool                 // reports whether the game is over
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
