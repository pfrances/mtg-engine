package cards

import "mtg-engine/model"

func theWaspWinsomeAvenger() *model.OracleCard {
	return creatureCard(face("The Wasp, Winsome Avenger", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash, model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(hero()), func(ctx model.Ctx, targets []model.ObjectID) {
				gainUntilEndOfTurn(ctx, model.KeywordHexproof, targets...)
			})).Paragraph(3),
			model.WheneverThat(model.Attacks(model.This()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				attack, _ := attacks.First()
				return model.On(model.TargetPermanent(controlledBy(attack.Defending, creature())),
					func(ctx model.Ctx, targets []model.ObjectID) { ctx.Tap(targets...) })
			}).Paragraph(4),
		},
	}))
}
