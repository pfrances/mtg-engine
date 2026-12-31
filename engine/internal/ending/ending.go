// Package ending has a player concede the game (104.3a), and spells and abilities have players win or lose it, or make it a draw (104.2b, 104.3e, 104.4c).
// It keeps nothing: who is in the game and how it ends are the players'. It reads the game from the state the mechanics share and asks for what is another's through [Asks].
package ending

import (
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// result is how the game ends.
type result interface {
	EndIfDecided() bool       // once one player or none is left in it (104.2a, 104.4a), and reports whether it is over
	WinGame(p model.PlayerID) // 104.2b
	DrawGame()                // 104.4c
}

// priority is what telling and passing the priority of a player who leaves asks (800.4a), and giving it.
type priority interface {
	HasPriority(p model.PlayerID) bool
	PriorityHolderLeft() // it passes to the next player, or what every other player passed on happens
	GivePriority(p model.PlayerID)
}

// Asks is what the ways the game ends, and a player concedes, ask of the other mechanics and of the game.
type Asks interface {
	CheckInGame(p model.PlayerID) error
	LeaveGame(players []model.PlayerID) // at once (800.4a)
	result
	priority
	WithdrawDeclaration(p model.PlayerID) (lastAwaited bool) // of attackers or blockers, which the game waited on the player for (508.1, 509.1)
}

// Concede has player p concede: they leave the game immediately and lose it (104.3a), whatever any effect says (101.1), then the game goes on without them:
// a declaration of attackers or blockers it waited on them for is dropped, and their priority, if they had it, passes (800.4a).
// It returns the refusal of CheckInGame for a player who isn't in a game that goes on.
func Concede(w *world.State, g Asks, p model.PlayerID) error {
	if err := g.CheckInGame(p); err != nil {
		return err
	}
	hadPriority := g.HasPriority(p)
	g.LeaveGame([]model.PlayerID{p})
	g.EndIfDecided() // 104.2a: here, as the game may wait on p for nothing; once it is over, what follows does nothing (104.1)
	switch {
	case g.WithdrawDeclaration(p):
		g.GivePriority(w.Turn.Active()) // 508.2, 509.2
	case hadPriority:
		g.PriorityHolderLeft()
	}
	return nil
}

// Win has player p win the game, which ends it at once (104.1, 104.2b), unless a rule says they can't (101.2); a player who has left the game wins nothing (800.4a).
func Win(w *world.State, g Asks, p model.PlayerID) {
	if w.InGame(p) && !rules.AppliesTo[model.CantWinGame](w, p) {
		g.WinGame(p)
	}
}

// Lose has the players lose the game, all at once (104.3e): each leaves it (104.5), and it ends if one player or none is left (104.2a, 104.4a).
// One who has left already, or named twice, loses once, and one a rule says can't lose stays (101.2).
func Lose(w *world.State, g Asks, players ...model.PlayerID) {
	cantLose := func(p model.PlayerID) bool { return rules.AppliesTo[model.CantLoseGame](w, p) }
	g.LeaveGame(slices.DeleteFunc(w.Players.APNAP(w.Turn.Active(), players), cantLose))
	g.EndIfDecided()
}

// Draw makes the game a draw (104.4c).
func Draw(_ *world.State, g Asks) { g.DrawGame() }
