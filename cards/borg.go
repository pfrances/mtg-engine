package cards

import "mtg-engine/model"

func borgToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Borg Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Borg"), Power: 1, Toughness: 1,
	})
}
