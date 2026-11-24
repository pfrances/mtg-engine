package cards

import "mtg-engine/model"

// Each opponent sacrifices a creature or planeswalker of their choice and gets a poison counter.
func vraskasFall() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Vraska's Fall", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
	}, model.NewSpellAbility(func(ctx model.Ctx) {
		opponents := ctx.Opponents()
		ctx.SacrificeChosen(1, func(o model.Object) bool { return o.Is(model.CardTypeCreature) || o.Is(model.CardTypePlaneswalker) }, opponents...)
		ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
	}))
}
