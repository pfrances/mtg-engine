package cards

import "mtg-engine/model"

func generousGift() *model.OracleCard {
	return destroysAndGivesAToken("Generous Gift", model.ObjectFilter{}, elephantToken())
}

func elephantToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Elephant Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elephant"),
		Power: 3, Toughness: 3, ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
