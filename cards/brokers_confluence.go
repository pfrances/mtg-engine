package cards

import "mtg-engine/model"

// Choose three. You may choose the same mode more than once.
// • Proliferate.
// • Target creature phases out.
// • Counter target activated or triggered ability.
func brokersConfluence() *model.OracleCard {
	return model.PartlyWired(model.Instant(face("Brokers Confluence", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(3, 3,
				model.NewMode("Proliferate.", model.Do(model.Ctx.Proliferate)),
				model.NewMode("Target creature phases out.",
					model.On(model.TargetPermanent(creature()), func(model.Ctx, []model.ObjectID) {})),
				model.NewMode("Counter target activated or triggered ability.",
					model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })),
			).MoreThanOnce()},
		},
	})), "the mode \"Target creature phases out\", which targets and does nothing: the engine can't phase a permanent out (702.26)")
}
