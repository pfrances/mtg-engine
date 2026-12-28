package cards

import "mtg-engine/model"

func infinityFormula() *model.OracleCard {
	return model.Permanent(face("Infinity Formula", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Attach(ctx.Source(), targets[0])
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 2})},
					model.GrantAbility{Ability: model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) }))},
				},
			}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
