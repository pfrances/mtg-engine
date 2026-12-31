package cards

import "mtg-engine/model"

func avengersQuinjet() *model.OracleCard {
	heroCreature := creature()
	heroCreature.Subtypes = model.ListOf(subtypeHero)
	assemble := model.ChooseOne(
		model.NewMode("You may put a Hero creature card from your hand onto the battlefield", model.Do(func(ctx model.Ctx) {
			if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), heroCreature)); ok {
				ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(ctx.You())}, card)
			}
		})),
		model.NewMode("Return target Hero creature card from your graveyard to your hand", model.On(
			model.TargetCardIn(model.ZoneGraveyard, youOwn(heroCreature)),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.PutIntoHand(targets...) })),
	)
	return model.Permanent(face("Avengers Quinjet", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), assemble).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), assemble).Paragraph(2),
			model.Crew(3),
		},
	}))
}
