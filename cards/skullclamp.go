package cards

import "mtg-engine/model"

func skullclamp() *model.OracleCard {
	equipped := model.ObjectFilter{AttachedToSource: true}
	return model.Permanent(face("Skullclamp", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: equipped},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: -1})}},
			}},
			model.Whenever(model.Dies(model.A(equipped)), model.Do(func(ctx model.Ctx) { ctx.Draw(2, ctx.You()) })).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(1)}),
		},
	}))
}
