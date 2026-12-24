package cards

import "mtg-engine/model"

func juratiCordialQueen() *model.OracleCard {
	artifactToken := youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Token: true})
	return creatureCard(face("Jurati, Cordial Queen", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.OneOrMore(artifactCreature()).ControlledBy(model.You()), model.APlayer()),
				model.On(model.TargetPermanent(artifactToken), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, target := range targets {
						ctx.CreateTokenCopies(target, nil)
					}
				})).Paragraph(1),
		},
	}))
}
