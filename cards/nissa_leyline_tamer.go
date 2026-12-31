package cards

import "mtg-engine/model"

func nissaLeylineTamer() *model.OracleCard {
	return creatureCard(face("Nissa, Leyline Tamer", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(drawACard).ThenCountingResolutions(func(ctx model.Ctx, times int) {
				if times != 1 {
					return
				}
				found, rest := revealUntilOne(ctx, ctx.You(), isCreatureCard)
				ctx.PutOntoBattlefield(model.Entering{}, found...)
				ctx.PutIntoLibrary(onTheBottomInARandomOrder(), rest...)
			})).Paragraph(2),
		},
	}))
}
