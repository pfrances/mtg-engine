// Package choosing is what reads or builds a choice of package choices without the game, such as which answers the choice itself allows.
// The engine has the choices made.
package choosing

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// Announceable reports whether as many modes as required can be chosen among the options (700.2a); none may be required, and then none need be among them.
func Announceable(o choices.Options) bool {
	return len(o.Modes) >= o.Least || o.MoreThanOnce && len(o.Modes) > 0
}

// Legal reports whether the options of the indexes can be chosen.
func Legal(c *choices.Choice, chosen []int) bool {
	if len(chosen) < c.Least || len(chosen) > c.Most {
		return false
	}
	for i, n := range chosen {
		if n < 0 || n >= len(c.Options) || (!c.MoreThanOnce && slices.Contains(chosen[:i], n)) {
			return false
		}
		if c.Opponents != nil && slices.ContainsFunc(chosen[:i], func(o int) bool { return c.Opponents[o] == c.Opponents[n] }) {
			return false
		}
	}
	if c.LeastAmong > 0 {
		among := 0
		for _, i := range c.Among {
			among += TimesChosen(chosen, i)
		}
		if among < c.LeastAmong {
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
func Same(c, other *choices.Choice) bool {
	return slices.Equal(c.Options, other.Options) && c.Player == other.Player && c.Object == other.Object && c.Purpose == other.Purpose && c.Text == other.Text &&
		c.Least == other.Least && c.Most == other.Most && c.MoreThanOnce == other.MoreThanOnce && c.Ordered == other.Ordered && c.LeastTotal == other.LeastTotal && slices.Equal(c.Opponents, other.Opponents) &&
		c.LeastAmong == other.LeastAmong && slices.Equal(c.Among, other.Among)
}

// Forced reports whether there is only one way to choose, which no player is asked about.
func Forced(c *choices.Choice) bool {
	return c.Most == 0 || (c.Least == len(c.Options) && !c.MoreThanOnce && (!c.Ordered || c.Least == 1)) || (c.Least == c.Most && len(c.Options) == 1)
}

// Split returns the split of a shield's choice (615.7) that gives the damage of [choices.Choice.Among] its LeastAmong first, then each damage in turn, the options in order,
// as much of it as is left to choose.
func Split(c *choices.Choice) []int {
	var chosen []int
	for _, i := range c.Among {
		chosen = append(chosen, slices.Repeat([]int{i}, min(c.Options[i].Number, c.LeastAmong-len(chosen)))...)
	}
	for i, o := range c.Options {
		chosen = append(chosen, slices.Repeat([]int{i}, min(o.Number-TimesChosen(chosen, i), c.Most-len(chosen)))...)
	}
	return chosen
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
func ObjectOptions(ids []model.ObjectID) []choices.Option {
	options := make([]choices.Option, len(ids))
	for i, id := range ids {
		options[i] = choices.Option{Kind: choices.OptionKindObject, Object: id}
	}
	return options
}

// TextOptions returns an option of each text, numbered as listed.
func TextOptions(texts []string) []choices.Option {
	options := make([]choices.Option, len(texts))
	for i, text := range texts {
		options[i] = choices.Option{Kind: choices.OptionKindText, Number: i, Text: text}
	}
	return options
}

// TargetOption returns the option of the target, an object or else a player.
func TargetOption(t model.Target) choices.Option {
	if t.Object == 0 {
		return choices.Option{Kind: choices.OptionKindPlayer, Player: t.Player}
	}
	return choices.Option{Kind: choices.OptionKindObject, Object: t.Object}
}

// TargetOf returns the target the option is of.
func TargetOf(o choices.Option) model.Target { return model.Target{Object: o.Object, Player: o.Player} }

// RecipientOf returns the option, a permanent or else a player, as what damage is dealt to (120.1).
func RecipientOf(o choices.Option) model.Recipient {
	if o.Object != 0 {
		return model.RecipientObject(o.Object)
	}
	return model.RecipientPlayer(o.Player)
}
