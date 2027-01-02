package engine

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// Chooser makes the choices players make while the game does something; see [choices.Choice]. It looks at the game as the player who chooses sees it, whatever the card that asks: what they may not look at (400.2) is hidden from it as from [Game.ViewOf]'s.
//
// [Game.Clone] gives the clone the same Chooser, so a Chooser shared by clones must hold no mutable state that affects what it chooses,
// or what is chosen in one game would depend on what was chosen in the other: a randomized policy should be stateless (drawing from nothing it owns), or be created per game.
type Chooser interface {
	// Choose returns the options chosen, by index among those of the choice.
	// The engine checks this choice: if it isn't legal, it takes [DefaultChooser]'s instead, keeps it as its fault ([Game.Fault]) and tells of it if the game checks its choices ([Checks.Choices]).
	// When ok is false, the Chooser defers the choice, and the game waits on it, see [Game.WaitsOn].
	// A division of combat damage can be refused though it assigns each blocker the number of its option, as the total assignment is checked (510.1e),
	// one among targets if it gives a target nothing (601.2d),
	// targets of which two are of one opponent where each is that of a different opponent ([choices.Choice.Opponents]),
	// a shield's split that gives the damage of [choices.Choice.Among] less than LeastAmong,
	// and creatures that crew whose total power is too low ([choices.Choice.LeastTotal]); [DefaultChooser]'s are always accepted.
	Choose(v PlayerView, c choices.Choice) (chosen []int, ok bool)
}

// Deferring is the [Chooser] that defers every choice: the game waits on each, for its player to make through [Game.Choose], except where it can't,
// in a game that keeps nothing to go on from ([Config.Unreplayable]) or that is over (104.1), where the choice is made as [DefaultChooser] would.
type Deferring struct{}

var _ Chooser = Deferring{}

// Choose defers the choice.
func (Deferring) Choose(PlayerView, choices.Choice) (chosen []int, ok bool) { return nil, false }

// DefaultChooser makes every choice by a fixed policy, the same whatever the game.
type DefaultChooser struct{}

var _ Chooser = DefaultChooser{}

// Choose chooses, when proliferating, what gains the player; not the player themself, if it can, for a target, as what a player targets with an ability usually harms that player;
// no card to put on the bottom or into the graveyard when scrying, surveilling or exploring, and no mulligan; 1 to each target that something is divided among, then the rest to the last; lethal damage to each blocker in turn, then the rest to what is attacked, or to the last blocker if that isn't offered; a shield prevents the damage in the order of the options; every object to be ordered, in the order given, which for triggered abilities is by trigger event,
// in the order the events happened, then by source, in the order the sources became objects; to pay, colorless mana first, then colors in WUBRG order;
// when searching or beginning the game with cards on the battlefield, as many cards as it may; when tapping creatures for a total power, the first of a positive one until they reach it; and otherwise the first options, one if it may, or else as few as it must.
func (d DefaultChooser) Choose(v PlayerView, c choices.Choice) (chosen []int, ok bool) {
	switch {
	case c.Purpose.Action == model.ActionProliferate:
		return d.proliferate(v, c), true
	case c.Purpose.Action == model.ActionScry || c.Purpose.Action == model.ActionSurveil || c.Purpose.Action == model.ActionExplore:
		return nil, true // keeps every card on top, which is what choosing none does
	case c.Purpose.Action == model.ActionMulligan:
		return nil, true // keeps the hand, which is what choosing none does
	case c.Purpose.Action == model.ActionAssignDamage:
		return d.assignDamage(c), true
	case c.Purpose.Action == model.ActionPreventDamage:
		return d.preventDamage(c), true
	case c.Purpose.Action == model.ActionTarget && c.Most == 1 && len(c.Options) > 1 && c.Options[0] == (choices.Option{Kind: choices.OptionKindPlayer, Player: c.Player}):
		return []int{1}, true
	}
	if c.LeastTotal > 0 {
		return d.reachTotal(c), true
	}
	n := max(c.Least, min(c.Most, 1))
	if c.Purpose.Action == model.ActionSearch || c.Purpose.Action == model.ActionBeginOnBattlefield {
		n = c.Most
	}
	for i := range n {
		chosen = append(chosen, min(i, len(c.Options)-1)) // the last one again, when it may be
	}
	return chosen, true
}

// assignDamage assigns lethal damage to each blocker in turn, and the rest to the last option: what is attacked, for an attacker with trample (702.19b), unless it is one of the blockers, or else the last blocker;
// lethal damage is the number of the blocker's option, which counts on what the attackers not yet asked can assign, as this division lets them.
func (DefaultChooser) assignDamage(c choices.Choice) []int {
	var chosen []int
	for i, o := range c.Options {
		n := c.Most - len(chosen)
		if i < len(c.Options)-1 {
			n = min(n, o.Number)
		}
		chosen = append(chosen, slices.Repeat([]int{i}, n)...)
	}
	return chosen
}

// reachTotal chooses the options of a positive number, in order, until their numbers reach the least total: the first are those of a set the player can pay with, if there is one.
func (DefaultChooser) reachTotal(c choices.Choice) []int {
	var chosen []int
	total := 0
	for i, o := range c.Options {
		if total < c.LeastTotal && o.Number > 0 {
			chosen, total = append(chosen, i), total+o.Number
		}
	}
	return chosen
}

// preventDamage has the shield prevent what it must of some of the damage ([choices.Choice.Among]), then each damage in turn, the options in order, as much of it as the shield has left.
func (DefaultChooser) preventDamage(c choices.Choice) []int { return choosing.Split(&c) }

// proliferate chooses what gains the player from one more counter of each kind: the permanents they control that have a +1/+1 counter and no -1/-1 counter,
// the permanents other players control that have a -1/-1 counter and no +1/+1 counter, and the opponents who have a poison counter.
// It never chooses the player, whose only counters can be poison counters.
func (DefaultChooser) proliferate(v PlayerView, c choices.Choice) []int {
	var chosen []int
	for i, o := range c.Options {
		if o.Kind == choices.OptionKindPlayer {
			if other, _ := v.Player(o.Player); o.Player != c.Player && other.Counters.Of(model.CounterKindPoison) > 0 {
				chosen = append(chosen, i)
			}
			continue
		}
		permanent, _ := v.Object(o.Object)
		plus, minus := permanent.Counters.Of(model.CounterKindPlusOnePlusOne) > 0, permanent.Counters.Of(model.CounterKindMinusOneMinusOne) > 0
		if mine := permanent.Controller == c.Player; (mine && plus && !minus) || (!mine && minus && !plus) {
			chosen = append(chosen, i)
		}
	}
	return chosen
}
