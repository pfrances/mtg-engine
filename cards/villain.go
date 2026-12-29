package cards

import "mtg-engine/model"

const subtypeVillain = "Villain"

// villain is "Villain": a permanent with the creature type, whatever its card types.
func villain() model.ObjectFilter { return model.ObjectFilter{Subtypes: model.ListOf(subtypeVillain)} }
