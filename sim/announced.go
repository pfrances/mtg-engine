package sim

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// announcedChoice is a choice the game asked of an announcement, and the indexes of what it chose.
type announcedChoice struct {
	choice choices.Choice
	chosen []int
}

// note keeps what the announcement chose, and returns it.
func (n *announcement) note(c choices.Choice, chosen []int) []int {
	n.asked = append(n.asked, announcedChoice{c, chosen})
	return chosen
}

// payable reports whether the player can pay for the spell with what the last try chose, as [engine.PlayerView.CastCost] says, so that a game that then refused it for its mana
// was wrong to (#134). Choices CastCost refuses count as payable: the game accepted them up to their payment.
func (n *announcement) payable(v engine.PlayerView) bool {
	total, err := v.CastCost(n.action.Object, n.castChoices(v))
	return err != nil || total.Payable
}

// castChoices returns what the last try chose as [engine.PlayerView.CastCost] takes it. The game doesn't ask for a choice that can be made one way only, which is filled in here.
// What is named for the cost is left out, CastCost not checking it.
func (n *announcement) castChoices(v engine.PlayerView) engine.CastChoices {
	cast := engine.CastChoices{Proposal: n.action.Proposal, X: n.x, GiftTo: n.giftTo}
	options := v.CastOptions(n.action.Object, cast)
	asked := n.asked
	// next returns the indexes chosen if the next choice asked is the one that matches, as they are asked in the order they are filled in.
	next := func(matches func(choices.Choice) bool) (chosen []int, ok bool) {
		if len(asked) == 0 || !matches(asked[0].choice) {
			return nil, false
		}
		chosen, asked = asked[0].chosen, asked[1:]
		return chosen, true
	}
	modes, ok := next(func(c choices.Choice) bool { return c.Purpose.Action == model.ActionChooseMode })
	if ok {
		modes = slices.Sorted(slices.Values(modes)) // in the order printed
	} else {
		for i := range max(options.Least, 1) {
			modes = append(modes, min(i, len(options.Modes)-1))
		}
	}
	var instances []choices.TargetOptions
	for _, i := range modes {
		m := options.Modes[i]
		if len(options.Modes) > 1 || m.Text != "" { // a spell that isn't modal has no mode to name
			cast.Modes = append(cast.Modes, m.Mode)
		}
		for _, t := range m.Targets {
			t.Candidates = t.Open(cast.Targets)
			targets := t.Candidates[:t.Least] // the only ones
			chosen, ok := next(func(c choices.Choice) bool {
				return c.Purpose.Action == model.ActionTarget && c.Text == m.Text && c.Least == t.Least && areTargets(c.Options, t.Candidates)
			})
			if ok {
				targets = nil
				for _, j := range chosen {
					targets = append(targets, t.Candidates[j])
				}
			}
			cast.Targets = append(cast.Targets, targets)
			instances = append(instances, t)
		}
	}
	for i, t := range instances {
		targets := cast.Targets[i]
		if t.Divide == 0 || len(targets) == 0 {
			continue
		}
		if cast.Division == nil {
			cast.Division = make([][]int, len(instances))
		}
		shares := slices.Repeat([]int{1}, len(targets))
		chosen, ok := next(func(c choices.Choice) bool {
			return c.Purpose.Action == model.ActionDivide && areTargets(c.Options, targets)
		})
		switch {
		case ok:
			clear(shares)
			for _, j := range chosen {
				shares[j]++
			}
		case len(targets) == 1:
			shares[0] = t.Divide
		}
		cast.Division[i] = shares
	}
	return cast
}

// areTargets reports whether the options of a choice are those targets, in order.
func areTargets(options []choices.Option, targets []model.Target) bool {
	return slices.EqualFunc(options, targets, func(o choices.Option, t model.Target) bool { return targetOf(o) == t })
}
