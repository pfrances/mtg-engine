package cards

import "mtg-engine/model"

func flameOn() *model.OracleCard {
	return model.Sorcery(face("Flame On!", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				x := len(ctx.Graveyard(ctx.You(), model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature, model.CardTypeLand)}))
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, x, targets...)
				gainUntilEndOfTurn(ctx, model.KeywordFlying, targets...)
			})},
		},
	}))
}
