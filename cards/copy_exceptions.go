package cards

import (
	"slices"

	"mtg-engine/model"
)

// nonlegendaryArtifact makes copiable values "except it isn't legendary and it's an artifact of that subtype in addition to its other types" (707.9a-b).
func nonlegendaryArtifact(v *model.CopiableValues, subtype string) {
	v.Supertypes &^= model.NewSupertypeSet(model.SupertypeLegendary)
	v.Types |= model.NewTypeSet(model.CardTypeArtifact)
	addSubtypes(v, subtype)
}

// addSubtypes makes copiable values "a [subtype] in addition to its other types" (707.9).
func addSubtypes(v *model.CopiableValues, subtypes ...string) {
	v.Subtypes = model.ListOf(append(slices.Collect(v.Subtypes.All), subtypes...)...)
}
