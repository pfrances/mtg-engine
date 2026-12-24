package layers

import "mtg-engine/model"

// Copied returns the copiable values a copy of an object acquires (707.2): those of its characteristics, the object's once the layer 1 effects on it have applied
// (613.2c), so that the copy of a copy has the values copied (707.3), with the exception the copy effect makes, nil for none (707.9).
func Copied(of Characteristics, except func(v *model.CopiableValues)) model.CopiableValues {
	values := of.Values.CopiableValues
	if except != nil {
		except(&values)
	}
	return values
}
