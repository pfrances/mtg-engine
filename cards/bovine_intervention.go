package cards

import "mtg-engine/model"

func bovineIntervention() *model.OracleCard {
	return destroysAndGivesAToken("Bovine Intervention", artifactOrCreature(), oxToken())
}

func oxToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ox Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Ox"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorWhite),
	})
}
