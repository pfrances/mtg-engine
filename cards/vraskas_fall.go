package cards

import "mtg-engine/model"

// Each opponent sacrifices a creature or planeswalker of their choice and gets a poison counter.
func vraskasFall() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Vraska's Fall", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				opponents := ctx.Opponents()
				ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}, opponents...)
				ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
			})},
		},
	})
}
