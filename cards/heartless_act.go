package cards

import "mtg-engine/model"

// Choose one —
// • Destroy target creature with no counters on it.
// • Remove up to three counters from target creature.
func heartlessAct() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Heartless Act", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Destroy target creature with no counters on it.",
					model.On(model.TargetPermanent(withNoCounters(creature())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
				model.NewMode("Remove up to three counters from target creature.",
					model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
						for _, target := range targets {
							ctx.RemoveUpTo(3, target)
						}
					})),
			)},
		},
	})
}
