package cards

import "mtg-engine/model"

// Choose one —
// • Destroy target creature with no counters on it.
// • Remove up to three counters from target creature.
func heartlessAct() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Heartless Act", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
	}, model.ChooseOne(
		model.NewMode("Destroy target creature with no counters on it.",
			model.OnTarget(model.TargetPermanent(withNoCounters(creature())), func(ctx model.Ctx, target model.ObjectID) { ctx.Destroy(target) })),
		model.NewMode("Remove up to three counters from target creature.",
			model.OnTarget(model.TargetPermanent(creature()), func(ctx model.Ctx, target model.ObjectID) { ctx.RemoveUpTo(3, target) })),
	))
}
