package cards

import "mtg-engine/model"

func basiliskCollar() *model.OracleCard {
	return model.Permanent(face("Basilisk Collar", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordDeathtouch, model.KeywordLifelink)}},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
