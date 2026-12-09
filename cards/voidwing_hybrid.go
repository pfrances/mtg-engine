package cards

import "mtg-engine/model"

func voidwingHybrid() *model.OracleCard {
	return model.Permanent(face("Voidwing Hybrid", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.Proliferate(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Source())
			})).Paragraph(3).
				FunctioningIn(model.ZoneGraveyard),
		},
	}))
}
