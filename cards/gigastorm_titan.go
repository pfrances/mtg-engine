package cards

import "mtg-engine/model"

// This spell costs {3} less to cast if you've cast another spell this turn.
func gigastormTitan() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Gigastorm Titan", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental"), Power: 4, Toughness: 4,
		CostModifiers: []model.CostModifier{model.ThisCostsLess(3, func(v model.View) bool { return v.SpellsCast(v.You()) > 0 })},
	})
}
