package cards

import "mtg-engine/model"

func vanquishersBanner() *model.OracleCard {
	return model.Permanent(face("Vanquisher's Banner", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseType),
			creaturesOfChosenTypeGet(model.Fixed(model.PT{Power: 1, Toughness: 1})),
			model.Whenever(model.Cast(model.You(), model.A(ofChosenType(creature()))), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(3),
		},
	}))
}
