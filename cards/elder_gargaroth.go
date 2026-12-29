package cards

import "mtg-engine/model"

func elderGargaroth() *model.OracleCard {
	// "attacks or blocks": two abilities of one paragraph (603.2), as a creature does one of the two.
	chooseOne := model.ChooseOne(
		model.NewMode("Create a 3/3 green Beast creature token.", model.Do(func(ctx model.Ctx) { ctx.CreateTokens(beastToken(), 1) })),
		model.NewMode("You gain 3 life.", model.Do(func(ctx model.Ctx) { ctx.GainLife(3, ctx.You()) })),
		model.NewMode("Draw a card.", model.Do(drawACard)),
	)
	return creatureCard(face("Elder Gargaroth", model.CopiableValues{
		Keywords: keywords(model.KeywordReach, model.KeywordVigilance, model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), chooseOne).Paragraph(2),
			model.Whenever(model.Blocks(model.This()), chooseOne).Paragraph(2),
		},
	}))
}
