package cards

import "mtg-engine/model"

// This spell costs {2} less to cast if your opponents control three or more creatures.
// Reach
func lashwhipPredator() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lashwhip Predator", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 2}, Generic: 4},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Plant", "Beast"), Power: 5, Toughness: 7,
		Keywords: model.NewKeywordSet(model.KeywordReach),
		Cast: func(gs model.View, way model.CastWay) (bool, model.Cost) {
			ok, c := model.DefaultCast(gs, way)
			if len(gs.Permanents(anOpponentControls(creature()))) >= 3 {
				c.Mana.Generic -= 2
			}
			return ok, c
		},
	})
}
