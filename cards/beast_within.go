package cards

import "mtg-engine/model"

func beastWithin() *model.OracleCard {
	return destroysAndGivesAToken("Beast Within", model.ObjectFilter{}, beastToken())
}

func beastToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Beast Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Beast"),
		Power: 3, Toughness: 3, ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
