package cards

import "mtg-engine/model"

func twinshotSniper() *model.OracleCard {
	twoDamage := model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 2, targets...) })
	return creatureCard(face("Twinshot Sniper", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), twoDamage).Paragraph(2),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1, model.ColorRed), DiscardSelf: true}, Effect: twoDamage},
		},
	}))
}
