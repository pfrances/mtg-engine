package cards

import "mtg-engine/model"

// Choose three. You may choose the same mode more than once.
// • Proliferate.
// • Target creature phases out.
// • Counter target activated or triggered ability.
//
// TODO: phase the creature out (702.26), which the engine can't.
func brokersConfluence() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Brokers Confluence",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1, model.ColorBlue: 1}, Generic: 2},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(3, 3,
				model.NewMode("Proliferate.", model.Do(model.Ctx.Proliferate)),
				model.NewMode("Target creature phases out.",
					model.On(model.TargetPermanent(creature()), func(model.Ctx, []model.ObjectID) {})),
				model.NewMode("Counter target activated or triggered ability.",
					model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })),
			).MoreThanOnce()},
		},
	})
}
