package cards

import "mtg-engine/model"

func ltArexEverAdapting() *model.OracleCard {
	return creatureCard(face("Lt. Arex, Ever-Adapting", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.PowerAndToughnessEqualTo(func(v model.View) int { return differentlyNamed(v, v.Permanents(youControl(land()))) }),
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Draw(3, ctx.You())
				lands := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, 0, 3, ctx.Hand(ctx.You(), land()))
				ctx.PutOntoBattlefield(model.Entering{Tapped: true}, lands...)
			})).Paragraph(3),
		},
	}))
}
