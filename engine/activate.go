package engine

import (
	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Cost is a cost (118.1): an activation cost (602.1a), a spell's additional cost (118.8) or total cost (601.2f), or a cost an effect asks for as it resolves (118.12a).
// Its zero value is {0}, a cost paid by doing nothing (118.5). [cardtext.Cost] documents its fields and HasX.
type Cost = cardtext.Cost

// ErrNotFunctioning is returned when a player activates an ability of an object in a zone the ability doesn't function in (113.6): cycling on the battlefield (702.29a).
var ErrNotFunctioning = activating.ErrNotFunctioning

// ErrNoActivatedAbility is returned when a player activates an ability of an object that isn't an activated ability it has (602.1),
// or that is a mana ability, which doesn't use the stack and which [Game.TapForMana] or [Game.Perform] activates instead (605.3a-b).
var ErrNoActivatedAbility = activating.ErrNoActivatedAbility

// ErrCantActivateNow is returned when a player activates an ability that a restriction on its use forbids them to activate now (602.5b),
// such as one that reads "Activate only as a sorcery" (602.5d) or a loyalty ability a second time in a turn (606.3).
var ErrCantActivateNow = activating.ErrCantActivateNow

// ErrCantActivate is returned when a player activates an ability, a mana ability included, that a rule in force prohibits (602.5, 605.3, 101.2).
var ErrCantActivate = rules.ErrCantActivate

// ActivateAbility has player p activate the activated ability of the index, among the abilities of an object (602.2): a permanent they control, or a card or an emblem
// they own in a zone the ability functions in (113.6, [ErrNotFunctioning]), as a card with cycling in their hand or an emblem in the command zone (113.6p). They do so with the choices they make for it,
// its modes, the value of X and its targets (601.2b-c, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
// An illegal activation is undone (602.2, 734): the game is as it was before. One whose cost they can't pay, or not with what they name for it ([ErrIllegalPaid]), is refused with a [spellcast.Error]
// of [spellcast.StagePayment], as a spell is (601.2h, 602.2b).
func (g *Game) ActivateAbility(p model.PlayerID, id model.ObjectID, ability int, chosen CastChoices) error {
	chosen = chosen.clone()
	return g.act(func(g *Game) error {
		return activating.Activate((*activatingPort)(g), p, id, ability, chosen.Announced)
	})
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls that the choice names (305.6, 605.1a), with the choices it needs:
// it taps the permanent and adds the mana to the player's pool at once (605.3b). To pay for a spell or an ability the player needn't tap first: casting or activating it
// activates the mana abilities its cost needs (601.2g), as this does, except those that deal damage, pay life or sacrifice their permanent, which the player activates beforehand, with this or [Game.Perform].
func (g *Game) TapForMana(p model.PlayerID, id model.ObjectID, choice ManaChoice) error {
	return g.act(func(g *Game) error { return paying.TapForMana((*payingPort)(g), p, id, paying.ManaChoice(choice)) })
}
