package cards

import "mtg-engine/model"

func lumenClassFrigate() *model.OracleCard {
	return model.Permanent(face("Lumen-Class Frigate", model.CopiableValues{
		Abilities: append([]model.Ability{model.Station()}, model.Stations(
			model.StationSymbol{N: 2, Abilities: []model.Ability{getsPlusOnePlusOne(another(creatureYouControl()))}},
			model.StationSymbol{N: 12, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: ptBox("Lumen-Class Frigate")},
		)...),
	}))
}
