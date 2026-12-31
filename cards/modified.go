package cards

import (
	"slices"

	"mtg-engine/model"
)

// modified is what the filter says, "modified": with a counter on it, equipped, or enchanted by an Aura its controller controls (700.9).
func modified(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(v model.View, o model.Object) bool {
		return !o.Counters.IsZero() || slices.ContainsFunc(v.Permanents(model.ObjectFilter{}), func(id model.ObjectID) bool {
			a := v.Object(id)
			return a.AttachedTo == o.ID && (a.Subtypes.Has("Equipment") || a.Subtypes.Has("Aura") && a.Controller == o.Controller)
		})
	})
}
