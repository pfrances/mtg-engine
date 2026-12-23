package engine

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// Choice is a choice a player makes while the game does something, as opposed to the decisions the game waits on them for, which they make through the methods of [Game]
// (what they do with priority, the declarations of attackers and blockers): as a spell or ability resolves (608.2d), of the modes and targets of a triggered ability
// as it is put on the stack (603.3c-d), of what a spell or ability takes as it is cast or activated with [Game.Perform] (601.2b-c, 602.2b), of how what a spell or ability divides among its targets is divided (601.2d), of the color a mana ability activated with it adds (605.3b), of the order of triggered abilities (603.3b), of the mana that pays a cost (601.2h), of how combat damage is assigned (510.1c),
// whether a commander goes to the command zone (903.9a), which legendary permanent stays (704.5j), or which damage a shield prevents (615.7).
// [choosing.Choice] documents its fields.
type Choice = choosing.Choice

// Option is something a player can choose. [choosing.Option] documents its fields.
type Option = choosing.Option

// OptionKind is what an option is, which decides which fields of it mean something.
type OptionKind = choosing.OptionKind

// The kinds of option.
const (
	OptionKindObject          = choosing.OptionKindObject
	OptionKindPlayer          = choosing.OptionKindPlayer
	OptionKindNumber          = choosing.OptionKindNumber
	OptionKindColor           = choosing.OptionKindColor
	OptionKindCounter         = choosing.OptionKindCounter // one counter, of those on an object
	OptionKindText            = choosing.OptionKindText
	OptionKindMana            = choosing.OptionKindMana            // one mana of a pool
	OptionKindTriggered       = choosing.OptionKindTriggered       // a triggered ability that waits to be put on the stack
	OptionKindDo              = choosing.OptionKindDo              // doing what a player may do
	OptionKindForm            = choosing.OptionKindForm            // a form a card may be cast in: Form is which, Text the name it has in it
	OptionKindLibraryPosition = choosing.OptionKindLibraryPosition // a position in a library a card is put at: Number is which
)

// choiceAsking is what having a player make a [Choice] asks.
type choiceAsking interface {
	Choose(c Choice) []Option
}

// choose returns the options the player chooses, in the order chosen; the engine's only way to have a choice made of a [Choice].
func (g *Game) choose(c Choice) []Option {
	chosen := make([]Option, 0, c.Least)
	for _, i := range g.chosen(c) {
		chosen = append(chosen, c.Options[i])
	}
	return chosen
}

// chosen returns the indexes of the options the player chooses, which nothing changes.
func (g *Game) chosen(c Choice) []int {
	if choosing.Forced(&c) {
		chosen := make([]int, c.Least)
		for i := range chosen {
			chosen[i] = min(i, len(c.Options)-1)
		}
		return chosen
	}
	return g.ask(c)
}

// Causes returns the events that caused the triggered ability on the stack, of a card of a [Catalog], to trigger (603.2d); nil for a state trigger (603.8), which no event causes, or anything else.
func (g *Game) Causes(id model.ObjectID) []model.Event {
	if !g.objects.InZone(id, model.ZoneStack, 0) || g.objects.Object(id).Triggering() == nil {
		return nil
	}
	return g.objects.Object(id).Triggering().Causes()
}

// chooseX has player p announce the value of X of the spell or ability of the object (107.3a, 601.2b) among the values given, and returns it;
// least, the least value allowed, if none is given, which the cast or activation then refuses.
func chooseX(g choiceAsking, p model.PlayerID, id model.ObjectID, values []int, least int) int {
	if len(values) == 0 {
		return least
	}
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseX}, Least: 1, Most: 1}
	for _, x := range values {
		c.Options = append(c.Options, Option{Kind: OptionKindNumber, Number: x})
	}
	return g.Choose(c)[0].Number
}
