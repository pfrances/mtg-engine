package engine

import (
	"errors"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
)

// Cost is a cost (118.1): an activation cost (602.1a), a spell's additional cost (118.8) or total cost (601.2f), or a cost an effect asks for as it resolves (118.12a).
// Its zero value is {0}, a cost paid by doing nothing (118.5). [cardtext.Cost] documents its fields and HasX.
type Cost = cardtext.Cost

// ErrNoActivatedAbility is returned when a player activates an ability of a permanent that isn't an activated ability it has (602.1),
// or that is a mana ability, which doesn't use the stack and which [Game.TapForMana] activates instead (605.3a-b).
var ErrNoActivatedAbility = errors.New("permanent has no such activated ability")

// ErrNotEnoughLife is returned when a player activates an ability or casts a spell whose cost has them pay more life than their life total (119.4),
// or any life when a rule in force says they can't lose life (119.8).
var ErrNotEnoughLife = errors.New("not enough life to pay the cost")

// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has,
// or than there are among the permanents the cost names (118.3).
var ErrNotEnoughCounters = errors.New("not enough counters to pay the cost")

// ErrCantPutCounters is returned when a player activates an ability whose cost puts counters on its permanent, none of which a rule in force lets be put (614.17b, 601.2h).
var ErrCantPutCounters = errors.New("a rule in force keeps the counters the cost puts from being put")

// ErrCantActivateNow is returned when a player activates an ability that reads "Activate only as a sorcery" outside a main phase of their turn
// or while the stack isn't empty (602.5d).
var ErrCantActivateNow = errors.New("can't activate this ability now")

// ErrCantActivate is returned when a player activates an ability, a mana ability included, that a rule in force prohibits (602.5, 605.3, 101.2).
var ErrCantActivate = errors.New("a rule in force prohibits activating the ability")

// ActivateAbility has player p activate the activated ability of the index, among the abilities of a permanent they control (602.2), with the choices they make for it,
// its modes, the value of X and its targets (601.2b-c, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
// An illegal activation is undone (602.2, 734): the game is as it was before. One whose cost they can't pay, or not with what they name for it ([ErrIllegalPaid]), is refused with a [CastError]
// of [CastStagePayment], as a spell is (601.2h, 602.2b).
func (g *Game) ActivateAbility(p PlayerID, id ObjectID, ability int, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error {
		return g.activation.activateAbility((*activationPort)(g), p, id, ability, choices)
	})
}

// activatedAt returns the activated ability, not a mana ability, that is the one of the index among the abilities of an object with the characteristics (602.1, 605.3b);
// nil if that one isn't, or there is none. The index is valid as long as the abilities are the same, within one decision.
func activatedAt(c layers.Characteristics, i int) *cardtext.ActivatedDef {
	if i < 0 || i >= len(c.Abilities) {
		return nil
	}
	a, _ := c.Abilities[i].Def.(*cardtext.ActivatedDef)
	return a
}

// legalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
func legalX(c Cost, x int) bool { return x >= 0 && (x == 0 || c.HasX()) }

// hasEach reports whether the available options include every one of the wanted, each as many times as it is wanted.
func hasEach(available, wanted []Option) bool {
	left := slices.Clone(available)
	for _, w := range wanted {
		i := slices.Index(left, w)
		if i < 0 {
			return false
		}
		left = slices.Delete(left, i, i+1)
	}
	return true
}
