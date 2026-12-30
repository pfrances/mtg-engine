package cards

import "mtg-engine/model"

func myrRetriever() *model.OracleCard {
	return creatureCard(face("Myr Retriever", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, another(youOwn(artifact()))),
				func(ctx model.Ctx, cards []model.ObjectID) { ctx.ReturnToHand(cards...) })).Paragraph(1),
		},
	}))
}
