package cards

import "mtg-engine/model"

func forsakenMonument() *model.OracleCard {
	colorless := func(_ model.View, o model.Object) bool { return o.Colors() == 0 }
	return model.Permanent(face("Forsaken Monument", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(),
					Where: colorless,
				}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
			model.TriggeredManaAbility{TapsFor: model.ColorColorless, Adds: one(model.ColorColorless)},
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{Where: colorless})), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) })).Paragraph(3),
		},
	}))
}
