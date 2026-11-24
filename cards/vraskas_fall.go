package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
)

// Each opponent sacrifices a creature or planeswalker of their choice and gets a poison counter.
func vraskasFall() *engine.OracleCard {
	return engine.Instant(engine.CopiableValues{
		Name: "Vraska's Fall", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
	}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		opponents := ctx.Opponents()
		ctx.SacrificeChosen(1, engine.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}, opponents...)
		ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
	}))
}
