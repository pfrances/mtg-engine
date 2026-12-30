package cards

import "mtg-engine/model"

func emeriaShepherd() *model.OracleCard {
	return creatureCard(face("Emeria Shepherd", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(youControl(land()))), func(lands model.List[model.EnteredZone]) model.Effect {
				return model.On(model.TargetCardIn(model.ZoneGraveyard, permanentCard(youOwn(nonland()))), func(ctx model.Ctx, cards []model.ObjectID) {
					emeria(ctx, lands, cards)
				})
			}).Paragraph(2),
		},
	}))
}

// emeria is "you may return [the card] from your graveyard to your hand. If that land is a Plains, you may return that nonland permanent card to the
// battlefield instead.", the land read as it last was if it has left (608.2h).
func emeria(ctx model.Ctx, lands model.List[model.EnteredZone], cards []model.ObjectID) {
	land, ok := lands.First()
	if !ok || len(cards) == 0 {
		return
	}
	switch {
	case landOfType("Plains").Matches(ctx, ctx.Object(land.Object)) && ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}):
		ctx.PutOntoBattlefield(model.Entering{}, cards...)
	case ctx.May(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}):
		ctx.ReturnToHand(cards...)
	}
}
