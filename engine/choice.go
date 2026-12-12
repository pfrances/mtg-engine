package engine

import (
	"slices"

	"mtg-engine/model"
)

// Choice is a choice a player makes while the game does something, as opposed to the decisions the game waits on them for, which they make through the methods of [Game]
// (what they do with priority, the declarations of attackers and blockers): as a spell or ability resolves (608.2d), of the modes and targets of a triggered ability
// as it is put on the stack (603.3c-d), of the order of those (603.3b), of the mana that pays a cost (601.2h), of how combat damage is assigned (510.1c),
// whether a commander goes to the command zone (903.9a), which legendary permanent stays (704.5j), or which damage a shield prevents (615.7).
type Choice struct {
	Player PlayerID // who chooses
	// Object is the spell or ability resolving, or put on the stack, or what has the cost paid, the attacking creature or the commander;
	// 0 for an order of triggered abilities or for which legendary permanent stays. [Game.Causes] tells what caused a triggered ability on the stack to trigger, and [Game.Triggered] those that wait to be put on it.
	Object  ObjectID
	Purpose model.Purpose
	// Text is the mode whose targets are chosen; empty for any other choice.
	Text    string
	Options []Option
	// Least and Most are how many of the options are chosen, each once unless MoreThanOnce.
	Least, Most  int
	MoreThanOnce bool
	// Ordered reports whether the options are put in an order rather than chosen among.
	Ordered bool
}

// Option is something a player can choose.
type Option struct {
	Kind    OptionKind
	Object  ObjectID    // an object, the one a counter is on, or the source of a triggered ability
	Player  PlayerID    // a player
	Number  int         // a number; for a text, its index among those listed; for a triggered ability, its ID
	Color   Color       // a color, or the type of a mana
	Counter CounterKind // the kind of a counter
	Form    model.Form  // the form a card may be cast in
	Text    string      // a mode, or another option a text lists; for a form, the name it has in it; for a triggered ability, its condition
}

// OptionKind is what an option is, which decides which fields of it mean something.
type OptionKind int

const (
	OptionKindObject OptionKind = iota + 1
	OptionKindPlayer
	OptionKindNumber
	OptionKindColor
	OptionKindCounter // one counter, of those on an object
	OptionKindText
	OptionKindMana      // one mana of a pool
	OptionKindTriggered // a triggered ability that waits to be put on the stack
	OptionKindDo        // doing what a player may do
	OptionKindForm      // a form a card may be cast in: Form is which, Text the name it has in it
)

// legal reports whether the options of the indexes can be chosen.
func (c *Choice) legal(chosen []int) bool {
	if len(chosen) < c.Least || len(chosen) > c.Most {
		return false
	}
	for i, n := range chosen {
		if n < 0 || n >= len(c.Options) || (!c.MoreThanOnce && slices.Contains(chosen[:i], n)) {
			return false
		}
	}
	return true
}

// is reports whether it is the same choice as the other.
func (c *Choice) is(other *Choice) bool {
	return slices.Equal(c.Options, other.Options) && c.Player == other.Player && c.Object == other.Object && c.Purpose == other.Purpose && c.Text == other.Text &&
		c.Least == other.Least && c.Most == other.Most && c.MoreThanOnce == other.MoreThanOnce && c.Ordered == other.Ordered
}

// forced reports whether there is only one way to choose, which no player is asked about.
func (c *Choice) forced() bool {
	return c.Most == 0 || (c.Least == len(c.Options) && !c.MoreThanOnce && (!c.Ordered || c.Least == 1)) || (c.Least == c.Most && len(c.Options) == 1)
}

// timesChosen returns how many times the option of the index is among those chosen, by index.
func timesChosen(chosen []int, option int) int {
	n := 0
	for _, i := range chosen {
		if i == option {
			n++
		}
	}
	return n
}

func objectOptions(ids []ObjectID) []Option {
	options := make([]Option, len(ids))
	for i, id := range ids {
		options[i] = Option{Kind: OptionKindObject, Object: id}
	}
	return options
}

func textOptions(texts []string) []Option {
	options := make([]Option, len(texts))
	for i, text := range texts {
		options[i] = Option{Kind: OptionKindText, Number: i, Text: text}
	}
	return options
}

func targetOption(t Target) Option {
	if t.Object == 0 {
		return Option{Kind: OptionKindPlayer, Player: t.Player}
	}
	return Option{Kind: OptionKindObject, Object: t.Object}
}

func (o Option) target() Target { return Target{Object: o.Object, Player: o.Player} }

// recipient returns the option, a permanent or else a player, as what damage is dealt to (120.1).
func (o Option) recipient() model.Recipient {
	if o.Object != 0 {
		return model.RecipientObject(o.Object)
	}
	return model.RecipientPlayer(o.Player)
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
	if c.forced() {
		chosen := make([]int, c.Least)
		for i := range chosen {
			chosen[i] = min(i, len(c.Options)-1)
		}
		return chosen
	}
	return g.ask(c)
}

// Causes returns the events that caused the triggered ability on the stack, of a card of a [Catalog], to trigger (603.2d); nil for anything else.
func (g *Game) Causes(id ObjectID) []model.Event {
	if !g.objects.inZone(id, zoneStack, 0) || g.objects.byID[id].triggering == nil {
		return nil
	}
	return g.objects.byID[id].triggering.Causes()
}
