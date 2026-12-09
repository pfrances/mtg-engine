package cards

import "mtg-engine/model"

// (This land isn't a spell, it's affected by summoning sickness, and it has "{T}: Add {G}.").
func dryadArbor() *model.OracleCard {
	return model.Permanent(face("Dryad Arbor", model.CopiableValues{
		// the intrinsic ability of its Forest land type (305.6).
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorGreen)),
		},
	}))
}
