package cards

import "mtg-engine/model"

func colossusHammer() *model.OracleCard {
	return model.Permanent(face("Colossus Hammer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 10, Toughness: 10})}, model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
			model.Equip(model.Cost{Mana: cost(8)}),
		},
	}))
}
