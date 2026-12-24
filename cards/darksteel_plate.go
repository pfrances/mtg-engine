package cards

import "mtg-engine/model"

func darksteelPlate() *model.OracleCard {
	return model.Permanent(face("Darksteel Plate", model.CopiableValues{
		Keywords: keywords(model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
