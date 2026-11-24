package cards

import "mtg-engine/model"

func vraskasFall() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Vraska's Fall", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
	}, vraskasFallPoisons{})
}

// Each opponent sacrifices a creature or planeswalker of their choice and gets a poison counter.
type vraskasFallPoisons struct{ model.Spell }

func (vraskasFallPoisons) Resolve(ctx model.Ctx) {
	opponents := ctx.Opponents()
	ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}, opponents...)
	ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
}
