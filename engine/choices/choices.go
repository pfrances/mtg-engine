// Package choices holds what a player is asked to choose while the game does something, and among which options,
// and what can be chosen as a spell or ability is put on the stack (601.2b-d).
package choices

import (
	"slices"

	"mtg-engine/model"
)

// Choice is a choice a player makes while the game does something. One the game waits for is asked by engine.Game.Question and made with engine.Game.Choose,
// while what a player does with priority and the declarations of attackers and blockers are questions of other kinds, not choices. A choice is made as a spell or ability resolves (608.2d), of the modes and targets of a triggered ability
// as it is put on the stack (603.3c-d), of what a spell or ability takes as it is cast or activated with engine.Game.Perform (601.2b-c, 602.2b), of how what a spell or ability divides among its targets is divided (601.2d), of the color a mana ability activated with it adds (605.3b), of the order of triggered abilities (603.3b), of the mana that pays a cost (601.2h), of how combat damage is assigned (510.1c),
// whether a commander goes to the command zone (903.9a), which legendary permanent stays (704.5j), or which damage a shield prevents (615.7).
type Choice struct {
	Player model.PlayerID // who chooses
	// Object is the spell or ability resolving, or put on the stack, or what has the cost paid, the card or permanent of an action engine.Game.Perform does, the attacking creature or the commander;
	// 0 for an order of triggered abilities, for which legendary permanent stays or for the mana of a cost to attack or to block (508.1h, 509.1d). engine.Object.Causes tells what caused a triggered ability on the stack to trigger,
	// and engine.Game.Triggered those that wait to be put on it.
	Object  model.ObjectID
	Purpose model.Purpose
	// Text is the mode whose targets are chosen; empty for any other choice.
	Text string
	// Cost is the optional cost whose number of times is chosen ([model.ActionChooseTimes]), as a spell may have several (702.56b); zero for any other choice.
	Cost    model.OptionalCost
	Options []Option
	// Least and Most are how many of the options are chosen, each once unless MoreThanOnce.
	Least, Most  int
	MoreThanOnce bool
	// Opponents, if set, holds for each option the opponent it is that of: no two options of one opponent are chosen together, as with a target for each opponent (601.2c).
	Opponents []model.PlayerID
	// LeastTotal, if set, is what the Numbers of the options chosen add up to at least: the total power of the creatures that crew (702.122a).
	LeastTotal int
	// Among, if LeastAmong is set, are indexes of options, and LeastAmong is how many of those chosen are at least among them: what a shield prevents of the damage it
	// could be kept from preventing by being given to other damage (615.7).
	Among      []int
	LeastAmong int
	// Ordered reports whether the options are put in an order rather than chosen among.
	Ordered bool
}

// Option is something a player can choose.
type Option struct {
	Kind    OptionKind
	Object  model.ObjectID    // an object, the one a counter is on, or the source of a triggered ability
	Player  model.PlayerID    // a player
	Number  int               // a number; for a permanent tapped for a total power, the power it brings, the lower of its power now and once the mana is paid (702.122a, 601.2g-h); for a text, its index among those listed; for a triggered ability, its ID; for a damage a shield may prevent, its amount; for a blocker assigned combat damage, what is lethal to it, less what attackers not yet asked can assign to it (702.19b, 510.1e); for a position in a library, the [model.LibraryPosition]; for a spell being cast, the index of the optional cost or of the additional cost chosen
	Color   model.Color       // a color, or the type of a mana
	Mana    model.Mana        // the combination of mana a mana ability offered would add, for one that adds mana in any combination of colors
	Counter model.CounterKind // the kind of a counter
	Form    model.Form        // the form a card may be cast in
	Text    string            // a mode, or another option a text lists; for a form, the name it has in it; for a triggered ability, its condition
}

// OptionKind is what an option is, which decides which fields of it mean something.
type OptionKind int

// The kinds of option.
const (
	OptionKindObject OptionKind = iota + 1
	OptionKindPlayer
	OptionKindNumber
	OptionKindColor
	OptionKindCounter // one counter, of those on an object
	OptionKindText
	OptionKindMana            // one mana of a pool
	OptionKindTriggered       // a triggered ability that waits to be put on the stack
	OptionKindDo              // doing what a player may do, or paying a cost of a spell being cast: Number is then which
	OptionKindForm            // a form a card may be cast in: Form is which, Text the name it has in it
	OptionKindLibraryPosition // a position in a library a card is put at: Number is which
)

// ModeOption is a mode that can be chosen for a spell or ability (700.2a-b), one with a legal choice of targets. What isn't modal has one.
type ModeOption struct {
	Mode    int    // its index, in the order printed
	Text    string // its text; empty for the only mode of what isn't modal
	Targets []TargetOptions
}

// TargetOptions is what can be chosen for an instance of the word "target" (601.2c): at least and at most how many of the candidates.
type TargetOptions struct {
	Least, Most int
	Candidates  []model.Target
	// Opponents, if set, holds the opponent each candidate is that of: no two targets chosen are of one opponent, as with a target for each opponent.
	Opponents []model.PlayerID
	// Other reports whether no target chosen for an instance before this one may be chosen, "up to two other targets" ([TargetOptions.Open]).
	Other bool
	// Divide is what is divided among the targets chosen, each receiving at least 1 (601.2d); 0 for an instance that divides nothing.
	Divide int
}

// Open returns the candidates that may still be chosen, the targets of the instances before this one being those given (601.2c).
func (t TargetOptions) Open(earlier [][]model.Target) []model.Target {
	if !t.Other {
		return t.Candidates
	}
	return slices.DeleteFunc(slices.Clone(t.Candidates), func(c model.Target) bool {
		return slices.ContainsFunc(earlier, func(targets []model.Target) bool { return slices.Contains(targets, c) })
	})
}

// Options is what can be chosen as a spell or ability is put on the stack: at least and at most how many of the modes, each of them once unless it says otherwise (700.2d).
// engine.Game.CastOptions and engine.Game.ActivationOptions return it whatever the moment, whether or not the player can cast the spell or activate the ability now,
// so that a player can weigh what is out of reach, as engine.Game.Actions lists it,
// but for the values of X: a spell has none while the player can't begin to cast it (601.3).
// An ability has none while they may not begin to activate it (602.2, 602.5).
type Options struct {
	Least, Most  int
	MoreThanOnce bool
	Modes        []ModeOption
	// Paid are what the player may name for the cost: the objects a spell's total cost, its alternative and additional costs included, sacrifices, returns, discards or chooses (118.8, 118.9), or those an activated ability's taps, sacrifices, returns or discards (118.3, 400.3, 701.9a, 701.21a).
	// Of the permanents to tap, it has those in a naming with which they could pay the whole cost now, with the value of X in their choices, as the mana of one tapped can't pay the rest, the members of one such naming first,
	// and it has none when they can't pay the cost at all. Those tapped for a total power come the same way, any number of them (702.122a). What an activation costs doesn't depend on the modes and targets they have yet to choose (#222).
	Paid []model.ObjectID
	// X are the values of X, ascending, that the rules about casting allow (601.3a) and that the player can pay now, with their mana abilities too (601.2g-h),
	// counted as engine.Action.Payable counts them. No gap is filled,
	// as one may be payable where a smaller one isn't. A spell with {X} cast without paying it lists 0 alone (107.3b). It is empty for what has no X,
	// and when they can pay none. X life lists a value for each life they can pay, however many. As engine.Action.Payable is, they are computed before any mode or target is chosen,
	// though these may change the total cost (601.2f); engine.Game.CastCost gives it for the choices made.
	X []int
}
