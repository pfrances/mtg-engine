// Package choosing is what a player is asked to choose while the game does something, among which options, and which answers the choice itself allows,
// and what can be chosen as a spell or ability is put on the stack (601.2b-d).
// The engine has the choices made, and aliases these types in its public API.
package choosing

import (
	"slices"

	"mtg-engine/model"
)

// Choice is a choice a player makes while the game does something: engine.Choice, which says when.
type Choice struct {
	Player model.PlayerID // who chooses
	// Object is the spell or ability resolving, or put on the stack, or what has the cost paid, the card or permanent of an action engine.Game.Perform does, the attacking creature or the commander;
	// 0 for an order of triggered abilities, for which legendary permanent stays or for the mana of a cost to attack (508.1h). The engine's Object.Causes tells what caused a triggered ability on the stack to trigger,
	// and its Game.Triggered those that wait to be put on it.
	Object  model.ObjectID
	Purpose model.Purpose
	// Text is the mode whose targets are chosen; empty for any other choice.
	Text    string
	Options []Option
	// Least and Most are how many of the options are chosen, each once unless MoreThanOnce.
	Least, Most  int
	MoreThanOnce bool
	// Owners, if set, holds for each option the owner of the card it is: no two options of one owner are chosen together, as with a target for each opponent (601.2c).
	Owners []model.PlayerID
	// LeastTotal, if set, is what the Numbers of the options chosen add up to at least: the total power of the creatures that crew (702.122a).
	LeastTotal int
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
	// Owners, if set, holds the owner of each candidate, a card: no two targets chosen have one owner, as with a target for each opponent.
	Owners []model.PlayerID
	// Divide is what is divided among the targets chosen, each receiving at least 1 (601.2d); 0 for an instance that divides nothing.
	Divide int
}

// Options is what can be chosen as a spell or ability is put on the stack: at least and at most how many of the modes, each of them once unless it says otherwise (700.2d).
type Options struct {
	Least, Most  int
	MoreThanOnce bool
	Modes        []ModeOption
	// Paid are what the player may name for the cost: the objects a spell's additional cost sacrifices, discards or chooses (118.8), or those an activated ability's taps, sacrifices or discards (118.3, 701.9a, 701.21a).
	// Of the permanents to tap, it has those in a naming with which they could pay the whole cost now, with the value of X in their choices, as the mana of one tapped can't pay the rest, the members of one such naming first,
	// and it has none when they can't pay the cost at all. Those tapped for a total power come the same way, any number of them (702.122a). What an activation costs doesn't depend on the modes and targets they have yet to choose (#222).
	Paid []model.ObjectID
	// X are the values of X, ascending, that the rules about casting allow (601.3a) and that the player can pay now, with their mana abilities too (601.2g-h),
	// counted as engine.Action.Payable counts them, so without those the game can't undo. No gap is filled,
	// as one may be payable where a smaller one isn't. A spell with {X} cast without paying it lists 0 alone (107.3b). It is empty for what has no X,
	// and when they can pay none. X life lists a value for each life they can pay, however many. As engine.Action.Payable is, they are computed before any mode or target is chosen,
	// though these may change the total cost (601.2f); engine.Game.CastCost gives it for the choices made.
	X []int
}

// Announceable reports whether modes can be chosen among the options: there are enough of those that can be (700.2a).
func (o Options) Announceable() bool {
	return len(o.Modes) > 0 && (o.MoreThanOnce || len(o.Modes) >= o.Least)
}

// Legal reports whether the options of the indexes can be chosen.
func Legal(c *Choice, chosen []int) bool {
	if len(chosen) < c.Least || len(chosen) > c.Most {
		return false
	}
	for i, n := range chosen {
		if n < 0 || n >= len(c.Options) || (!c.MoreThanOnce && slices.Contains(chosen[:i], n)) {
			return false
		}
		if c.Owners != nil && slices.ContainsFunc(chosen[:i], func(o int) bool { return c.Owners[o] == c.Owners[n] }) {
			return false
		}
	}
	if c.LeastTotal > 0 {
		total := 0
		for _, n := range chosen {
			total += c.Options[n].Number
		}
		return total >= c.LeastTotal
	}
	return true
}

// Same reports whether the two are the same choice.
func Same(c, other *Choice) bool {
	return slices.Equal(c.Options, other.Options) && c.Player == other.Player && c.Object == other.Object && c.Purpose == other.Purpose && c.Text == other.Text &&
		c.Least == other.Least && c.Most == other.Most && c.MoreThanOnce == other.MoreThanOnce && c.Ordered == other.Ordered && c.LeastTotal == other.LeastTotal && slices.Equal(c.Owners, other.Owners)
}

// Forced reports whether there is only one way to choose, which no player is asked about.
func Forced(c *Choice) bool {
	return c.Most == 0 || (c.Least == len(c.Options) && !c.MoreThanOnce && (!c.Ordered || c.Least == 1)) || (c.Least == c.Most && len(c.Options) == 1)
}

// First returns the first of what was chosen, options or what they stand for; ok is false if nothing was.
func First[T any](chosen []T) (e T, ok bool) {
	if len(chosen) == 0 {
		return e, false
	}
	return chosen[0], true
}

// TimesChosen returns how many times the option of the index is among those chosen, by index.
func TimesChosen(chosen []int, option int) int {
	n := 0
	for _, i := range chosen {
		if i == option {
			n++
		}
	}
	return n
}

// ObjectOptions returns an option of each object, in their order.
func ObjectOptions(ids []model.ObjectID) []Option {
	options := make([]Option, len(ids))
	for i, id := range ids {
		options[i] = Option{Kind: OptionKindObject, Object: id}
	}
	return options
}

// TextOptions returns an option of each text, numbered as listed.
func TextOptions(texts []string) []Option {
	options := make([]Option, len(texts))
	for i, text := range texts {
		options[i] = Option{Kind: OptionKindText, Number: i, Text: text}
	}
	return options
}

// TargetOption returns the option of the target, an object or else a player.
func TargetOption(t model.Target) Option {
	if t.Object == 0 {
		return Option{Kind: OptionKindPlayer, Player: t.Player}
	}
	return Option{Kind: OptionKindObject, Object: t.Object}
}

// TargetOf returns the target the option is of.
func TargetOf(o Option) model.Target { return model.Target{Object: o.Object, Player: o.Player} }

// RecipientOf returns the option, a permanent or else a player, as what damage is dealt to (120.1).
func RecipientOf(o Option) model.Recipient {
	if o.Object != 0 {
		return model.RecipientObject(o.Object)
	}
	return model.RecipientPlayer(o.Player)
}
