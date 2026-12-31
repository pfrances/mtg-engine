package cards

import "mtg-engine/model"

func rescuePepperPotts() *model.OracleCard {
	return creatureCard(face("Rescue, Pepper Potts", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash, model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(1, model.TargetPermanent(another(youControl(artifactOrCreature())))),
				func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						wasArtifact := ctx.Object(id).Types.Has(model.CardTypeArtifact)
						ctx.ReturnToHand(id)
						if wasArtifact {
							ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
						}
					}
				})).Paragraph(3),
		},
	}))
}
