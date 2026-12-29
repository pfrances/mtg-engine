package engine

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// choose returns the options the player chooses, in the order chosen; the engine's only way to have a choice made of a [choices.Choice].
func (g *Game) choose(c choices.Choice) []choices.Option {
	chosen := make([]choices.Option, 0, c.Least)
	for _, i := range g.chosen(c) {
		chosen = append(chosen, c.Options[i])
	}
	return chosen
}

// chosen returns the indexes of the options the player chooses, which nothing changes.
func (g *Game) chosen(c choices.Choice) []int {
	if choosing.Forced(&c) {
		chosen := make([]int, c.Least)
		for i := range chosen {
			chosen[i] = min(i, len(c.Options)-1)
		}
		return chosen
	}
	return g.ask(c)
}

// chooseX has player p announce the value of X of the spell or ability of the object (107.3a, 601.2b) among the values given, and returns it;
// least, the least value allowed, if none is given, which the cast or activation then refuses.
func chooseX(choose func(choices.Choice) []choices.Option, p model.PlayerID, id model.ObjectID, values []int, least int) int {
	if len(values) == 0 {
		return least
	}
	c := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseX}, Least: 1, Most: 1}
	for _, x := range values {
		c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindNumber, Number: x})
	}
	return choose(c)[0].Number
}
