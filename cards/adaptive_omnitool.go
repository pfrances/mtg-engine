package cards

import "mtg-engine/model"

func adaptiveOmnitool() *model.OracleCard {
	return model.Permanent(face("Adaptive Omnitool", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := artifactsYouControl(v)
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			model.Whenever(model.Attacks(model.A(model.ObjectFilter{AttachedToSource: true})), model.Do(func(ctx model.Ctx) {
				revealFromTheTop(ctx, 6, artifact(), onTheBottomInARandomOrder())
			})).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(3)}),
		},
	}))
}
