package engine

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/model"
)

// WaitKind is what the game waits for a player to do.
type WaitKind int

// The kinds of wait, each with the methods of [Game] that tell what can be done and do it.
// With priority, [Game.PassPriority], [Game.CastSpell], [Game.ActivateAbility], [Game.TapForMana] and [Game.PlayLand] do what [Game.Perform] does, with the choices given at once rather than asked.
const (
	WaitKindPriority  WaitKind = iota + 1 // act or pass (117.1): [Game.Actions], [Game.Perform], [Game.PassPriority]
	WaitKindAttackers                     // declare attackers (508.1): [Game.AttackOptions], [Game.DeclareAttackers]
	WaitKindBlockers                      // declare blockers (509.1, 802.4): [Game.BlockOptions], [Game.DeclareBlockers]
	WaitKindChoice                        // make the choice of [Wait.Choice], in the act under way: [Game.Choose]
)

// Wait is what the game waits on, and of whom.
type Wait struct {
	Kind   WaitKind
	Player model.PlayerID // who it waits on
	Choice choices.Choice // for WaitKindChoice; the zero Choice otherwise
}

// Waits reports whether the game waits on a player, as it does until it is over (104.1).
func (g *Game) Waits() bool { return !g.outcome.Over() }

// WaitsOn returns what the game waits on, of whom; the zero Wait, of no kind, when it waits on nobody ([Game.Waits]).
// A game waits on a choice its [Chooser] didn't make at once: nobody has priority until [Game.Choose] makes it. It waits on it too while the Chooser is making the choice, and in a clone made then.
// The options and owners of [Wait.Choice] are the caller's own copies.
// A player declares attackers (508.1) or blockers (509.1) before anyone receives priority in the step, the attacked players one at a time in APNAP order (802.4).
func (g *Game) WaitsOn() Wait {
	switch {
	case !g.Waits():
		return Wait{}
	case g.waiting != nil:
		c := copyOfChoice(*g.waiting)
		return Wait{Kind: WaitKindChoice, Player: c.Player, Choice: c}
	}
	if p, attackers, ok := g.combat.DeclaringPlayer(&g.world, (*asks)(g)); ok {
		kind := WaitKindBlockers
		if attackers {
			kind = WaitKindAttackers
		}
		return Wait{Kind: kind, Player: p}
	}
	p, _ := priority.Holder(&g.world, (*asks)(g)) // a player has it in a game that goes on and waits on neither a choice nor a declaration
	return Wait{Kind: WaitKindPriority, Player: p}
}

// copyOfChoice returns the choice with its options in memory of its own, for code outside the game to have.
func copyOfChoice(c choices.Choice) choices.Choice {
	c.Options, c.Opponents, c.Among = slices.Clone(c.Options), slices.Clone(c.Opponents), slices.Clone(c.Among)
	return c
}
