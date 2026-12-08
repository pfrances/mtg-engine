package cards

import "mtg-engine/model"

// (This land isn't a spell, it's affected by summoning sickness, and it has "{T}: Add {G}.").
func dryadArbor() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Dryad Arbor", Oracle: "(This land isn't a spell, it's affected by summoning sickness, and it has \"{T}: Add {G}.\")",
		Types: model.NewTypeSet(model.CardTypeLand, model.CardTypeCreature), Subtypes: model.ListOf("Forest", "Dryad"),
		ColorIndicator: model.NewColors(model.ColorGreen), Power: 1, Toughness: 1,
		// the intrinsic ability of its Forest land type (305.6).
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorGreen)),
		},
	})
}
