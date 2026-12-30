package layers

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Copied returns the copiable values a copy of an object acquires (707.2): those of its characteristics, the object's once the layer 1 effects on it have applied
// (613.2c), so that the copy of a copy has the values copied (707.3), with the exception the copy effect makes, nil for none (707.9).
func Copied(of Characteristics, except func(v *model.CopiableValues)) model.CopiableValues {
	values := of.Values.CopiableValues
	if except != nil {
		except(&values)
	}
	return values
}

// becomeCopy returns the copiable values the latest stored copy effect, a resolution's or that of one entering as a copy for a duration,
// gives the permanent (707.4, 707.5, 613.2a, 613.7b), and the effect's timestamp;
// nil and 0 if none applies to it.
func becomeCopy(g resolutions, id model.ObjectID) (*cardtext.Face, cardtext.Timestamp) {
	for i := g.EffectCount() - 1; i >= 0; i-- {
		e := g.Effect(i)
		if !e.Parts.In(cardtext.LayerCopy) || !slices.Contains(e.Objects, id) {
			continue
		}
		for _, m := range e.Parts.Mods {
			if c, ok := m.(cardtext.CopyOf); ok {
				return c.Values, e.Timestamp
			}
		}
	}
	return nil, 0
}
