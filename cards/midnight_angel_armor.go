package cards

import "mtg-engine/model"

func midnightAngelArmor() *model.OracleCard {
	return model.Permanent(face("Midnight Angel Armor", model.CopiableValues{
		Abilities: []model.Ability{
			createsAndAttaches(soldierToken).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})},
					model.AddKeywords{Keywords: keywords(model.KeywordFlying, model.KeywordVigilance)},
				},
			}},
			model.Equip(model.Cost{Mana: cost(3)}),
		},
	}))
}
