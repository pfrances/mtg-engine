package cards

import "mtg-engine/model"

func trumpetingCarnosaur() *model.OracleCard {
	return creatureCard(face("Trumpeting Carnosaur", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { discover(ctx, 5) })).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2, model.ColorRed), DiscardSelf: true},
				Effect: model.On(model.TargetPermanent(creatureOrPlaneswalker()), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, t := range targets {
						ctx.Damage(ctx.Source(), 3, model.RecipientObject(t))
					}
				}),
			},
		},
	}))
}
