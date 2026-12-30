package cards_test

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// answering chooses the option of the text for the action, and as [engine.DefaultChooser] does otherwise.
type answering struct {
	action model.Action
	text   string
}

func (a answering) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != a.action {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == a.text })}, true
}
