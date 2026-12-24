package cards

import "mtg-engine/model"

func sunTitan() *model.OracleCard {
	cheapPermanent := where(youOwn(model.ObjectFilter{}), func(_ model.View, o model.Object) bool { return o.Types.IsPermanent() && o.ManaValue() <= 3 })
	giveBack := model.On(model.TargetCardIn(model.ZoneGraveyard, cheapPermanent), func(ctx model.Ctx, targets []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}) {
			ctx.PutOntoBattlefield(model.Entering{}, targets...)
		}
	})
	return creatureCard(face("Sun Titan", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), giveBack).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), giveBack).Paragraph(2),
		},
	}))
}
