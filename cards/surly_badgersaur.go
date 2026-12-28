package cards

import "mtg-engine/model"

func surlyBadgersaur() *model.OracleCard {
	return creatureCard(face("Surly Badgersaur", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(2),
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature, model.CardTypeLand)})),
				model.On(model.UpTo(1, model.TargetPermanent(anOpponentControls(creature()))), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, t := range targets {
						ctx.Fight(ctx.Source(), t)
					}
				})).Paragraph(3),
		},
	}))
}
