package cards

import "mtg-engine/model"

func strokeOfMidnight() *model.OracleCard {
	return destroysAndGivesAToken("Stroke of Midnight", nonland(), humanToken())
}

// humanToken is a "1/1 white Human creature token".
func humanToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Human Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorWhite),
	})
}
