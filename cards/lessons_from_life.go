package cards

import "mtg-engine/model"

func lessonsFromLife() *model.OracleCard {
	return model.Sorcery(face("Lessons from Life", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(3, ctx.You())
				mayPutALandFromHand(ctx, true)
			})},
		},
	}))
}
