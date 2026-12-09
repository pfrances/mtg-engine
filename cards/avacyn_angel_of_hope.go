package cards

import "mtg-engine/model"

func avacynAngelOfHope() *model.OracleCard {
	return model.Permanent(face("Avacyn, Angel of Hope", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Another: true, Controller: model.You()}},
				Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)}},
			}},
		},
	}))
}
