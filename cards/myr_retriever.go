package cards

import "mtg-engine/model"

func myrRetriever() *model.OracleCard {
	return creatureCard(face("Myr Retriever", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Dies(model.This()), func(died model.List[model.LeftZone]) model.Effect {
				// "Another" than itself (201.5), which the trigger finds as the card it became as it died (400.7e).
				retriever, _ := died.First()
				other := where(youOwn(artifact()), func(_ model.View, o model.Object) bool { return o.ID != retriever.Became })
				return model.On(model.TargetCardIn(model.ZoneGraveyard, other), func(ctx model.Ctx, cards []model.ObjectID) { ctx.ReturnToHand(cards...) })
			}).Paragraph(1),
		},
	}))
}
