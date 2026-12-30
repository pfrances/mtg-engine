package cards

import "mtg-engine/model"

func darksteelCitadel() *model.OracleCard {
	return model.Permanent(face("Darksteel Citadel", model.CopiableValues{
		Keywords:  keywords(model.KeywordIndestructible),
		Abilities: []model.Ability{model.AddsMana(one(model.ColorColorless))},
	}))
}
