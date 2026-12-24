package cards

import "mtg-engine/model"

func sevenOfNineTertiaryAdjunct() *model.OracleCard {
	return creatureCard(face("Seven of Nine, Tertiary Adjunct", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: thatIsIrrelevant()},
		},
	}))
}

// thatIsIrrelevant is "Draw a card, then discard a card. When you discard a nonland card this way, put two charge counters on up to one target artifact." (603.12).
func thatIsIrrelevant() model.Effect {
	charge := model.On(model.UpTo(1, model.TargetPermanent(artifact())), func(ctx model.Ctx, artifacts []model.ObjectID) {
		ctx.PutCounters(model.CounterKindCharge, 2, artifacts...)
	})
	return model.Reflexive(func(trigger func(model.Ctx)) model.Effect {
		return model.Do(func(ctx model.Ctx) {
			ctx.Draw(1, ctx.You())
			for _, discarded := range ctx.Discard(model.Discarding{N: 1}, ctx.You()) {
				if !discarded.To.IsHidden() && !ctx.Object(discarded.Became).Types.Has(model.CardTypeLand) { // 701.9c
					trigger(ctx)
				}
			}
		})
	}, "when you discard a nonland card this way", charge)
}
