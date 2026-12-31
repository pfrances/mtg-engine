package cards

import "mtg-engine/model"

func rishkarsExpertise() *model.OracleCard {
	return model.Sorcery(face("Rishkar's Expertise", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(greatestPower(ctx), ctx.You())
				ctx.MayCastOneWithoutPaying(ctx.Hand(ctx.You(), model.ObjectFilter{}), model.AnySpell, model.AtMost(5))
			})},
		},
	}))
}
