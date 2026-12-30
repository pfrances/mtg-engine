package cards

import "mtg-engine/model"

// soldierToken is a "1/1 white Soldier creature token".
func soldierToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Soldier Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Soldier"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorWhite),
	})
}
