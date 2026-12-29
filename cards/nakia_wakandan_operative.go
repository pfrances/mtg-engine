package cards

import "mtg-engine/model"

func nakiaWakandanOperative() *model.OracleCard {
	creatureOrVehicle := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Vehicle")
	})
	return creatureCard(face("Nakia, Wakandan Operative", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youOwn(commander()))), model.Do(becomeMonarch)).Paragraph(2),
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: model.Generic(2), Tap: true},
				SorcerySpeed: true,
				Effect: model.On(model.TargetPermanent(creatureOrVehicle), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, targets...)
				}),
			},
		},
	}))
}
