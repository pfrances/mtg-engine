package cards

import "mtg-engine/model"

func grizzlyBears() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Grizzly Bears", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Bear"), Power: 2, Toughness: 2})
}
