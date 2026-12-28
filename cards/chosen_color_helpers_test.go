package cards_test

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// paintingWith chooses its color as a permanent asks for one as it enters, and as [engine.DefaultChooser] does otherwise.
type paintingWith model.Color

func (p paintingWith) Choose(g *engine.Game, c engine.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseColor {
		return engine.DefaultChooser{}.Choose(g, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Color == model.Color(p) })}, true
}
