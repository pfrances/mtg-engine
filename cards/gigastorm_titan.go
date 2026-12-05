package cards

import "mtg-engine/model"

// This spell costs {3} less to cast if you've cast another spell this turn.
func gigastormTitan() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Gigastorm Titan", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental"), Power: 4, Toughness: 4,
		Cast: func(gs model.View) []model.CastCost {
			costs := model.DefaultCast(gs)
			if gs.SpellsCast(gs.You()) > 0 {
				for i := range costs {
					costs[i].Cost.Mana.Generic -= 3
				}
			}
			return costs
		},
	})
}
