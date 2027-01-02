package cards_test

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// choosingText chooses the option of the text for the action, and as [engine.DefaultChooser] does otherwise.
type choosingText struct {
	action model.Action
	text   string
}

func (ct choosingText) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != ct.action {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == ct.text })}, true
}
