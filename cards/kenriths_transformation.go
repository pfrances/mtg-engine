package cards

import "mtg-engine/model"

func kenrithsTransformation() *model.OracleCard {
	return model.Permanent(face("Kenrith's Transformation", model.CopiableValues{
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(drawACard)).Paragraph(2),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.LoseAll{},
					model.SetColors{Colors: model.NewColors(green)},
					model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elk")}},
					model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})},
				},
			}},
		},
	}))
}
