package cards

import "mtg-engine/model"

func surlyBadgersaur() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("Surly Badgersaur", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(2),
		},
	})), "its third ability, by which it fights a creature: the engine has no fighting (701.14)")
}
