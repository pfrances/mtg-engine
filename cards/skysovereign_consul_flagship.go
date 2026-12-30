package cards

import "mtg-engine/model"

func skysovereignConsulFlagship() *model.OracleCard {
	// "Enters or attacks" is two trigger events, so two abilities of one paragraph (603.2).
	broadside := model.On(model.TargetPermanent(anOpponentControls(creatureOrPlaneswalker())), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Damage(ctx.Source(), 3, model.RecipientObjects(targets...)...)
	})
	return model.Permanent(face("Skysovereign, Consul Flagship", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), broadside).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), broadside).Paragraph(2),
			model.Crew(3),
		},
	}))
}
