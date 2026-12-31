package cards

import "mtg-engine/model"

func whispersilkCloak() *model.OracleCard {
	equipped := model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}
	return model.Permanent(face("Whispersilk Cloak", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: equipped,
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordShroud)}},
				Rules:   []model.ScopedRulesMod{{Scope: equipped, Mod: model.CantBeBlocked{}}},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
