package cards

import "mtg-engine/model"

func swordOfTheAnimist() *model.OracleCard {
	equipped := model.ObjectFilter{AttachedToSource: true}
	return model.Permanent(face("Sword of the Animist", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: equipped}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}},
			model.Whenever(model.Attacks(model.A(equipped)), model.Do(mayFetchATappedBasicLand)).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
