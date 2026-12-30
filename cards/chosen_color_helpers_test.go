package cards_test

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// paintingWith chooses its color as a permanent asks for one as it enters, and as [engine.DefaultChooser] does otherwise.
type paintingWith model.Color

func (p paintingWith) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseColor {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Color == model.Color(p) })}, true
}
