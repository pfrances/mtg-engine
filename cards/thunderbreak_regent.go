package cards

import "mtg-engine/model"

func thunderbreakRegent() *model.OracleCard {
	anOpponents := model.A(model.ObjectFilter{Controller: model.AnOpponent()})
	return creatureCard(face("Thunderbreak Regent", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesTheTargetOfSpellOrAbility(model.A(youControl(dragon())), anOpponents),
				model.DoThat(func(ctx model.Ctx, targeted model.List[model.BecameTarget]) {
					e, _ := targeted.First()
					ctx.Damage(ctx.Source(), 3, model.RecipientPlayer(ctx.Object(e.Of).Controller)) // "that player"
				})).Paragraph(2),
		},
	}))
}
