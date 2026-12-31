package engine

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/model"
)

// QuestionKind is what the game waits for a player to do.
type QuestionKind int

// The kinds of question, each with the methods of [Game] that tell what can be done and do it.
// With priority, [Game.PassPriority], [Game.CastSpell], [Game.ActivateAbility], [Game.TapForMana], [Game.PlayLand] and [Game.PlayLandAs] do what [Game.Perform] does, with the choices given at once rather than asked.
const (
	QuestionKindPriority  QuestionKind = iota + 1 // act or pass (117.1): [Game.Actions], [Game.Perform], [Game.PassPriority]
	QuestionKindAttackers                         // declare attackers (508.1): [Game.AttackOptions], [Game.DeclareAttackers]
	QuestionKindBlockers                          // declare blockers (509.1, 802.4): [Game.BlockOptions], [Game.DeclareBlockers]
	QuestionKindChoice                            // make the choice of [Question.Choice]: [Game.Answer]
)

// Question is what the game waits on, and whom it asks.
type Question struct {
	Kind   QuestionKind
	Player model.PlayerID // who is asked
	Choice choices.Choice // for QuestionKindChoice; the zero Choice otherwise
}

// Question returns what the game waits on; ok is false once the game is over (104.1).
// A game waits on a choice its [Chooser] didn't make at once: nobody has priority until [Game.Answer] answers it. It is the question too while the Chooser is making the choice, and in a clone made then.
// The options and owners of [Question.Choice] are the caller's own copies.
// A player declares attackers (508.1) or blockers (509.1) before anyone receives priority in the step, the attacked players one at a time in APNAP order (802.4).
func (g *Game) Question() (q Question, ok bool) {
	switch {
	case g.outcome.Over():
		return Question{}, false
	case g.waiting != nil:
		c := copyOfChoice(*g.waiting)
		return Question{Kind: QuestionKindChoice, Player: c.Player, Choice: c}, true
	}
	if p, attackers, ok := g.combat.DeclaringPlayer(&g.world, (*asks)(g)); ok {
		kind := QuestionKindBlockers
		if attackers {
			kind = QuestionKindAttackers
		}
		return Question{Kind: kind, Player: p}, true
	}
	p, _ := priority.Holder(&g.world, (*asks)(g)) // a player has it in a game that goes on and waits on neither a choice nor a declaration
	return Question{Kind: QuestionKindPriority, Player: p}, true
}

// copyOfChoice returns the choice with its options in memory of its own, for code outside the game to have.
func copyOfChoice(c choices.Choice) choices.Choice {
	c.Options, c.Opponents, c.Among = slices.Clone(c.Options), slices.Clone(c.Opponents), slices.Clone(c.Among)
	return c
}
