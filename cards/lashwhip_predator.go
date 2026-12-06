package cards

import "mtg-engine/model"

// This spell costs {2} less to cast if your opponents control three or more creatures.
// Reach.
func lashwhipPredator() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lashwhip Predator", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 2}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Plant", "Beast"), Power: 5, Toughness: 7,
		Keywords: model.NewKeywordSet(model.KeywordReach),
		Cast: model.CostsLessIf(model.Generic(2), func(v model.View, _ model.Casting) bool {
			return len(v.Permanents(anOpponentControls(creature()))) >= 3
		}),
	})
}
