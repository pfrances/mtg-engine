package cards

import "mtg-engine/model"

// Haste
// You may cast this card from your graveyard using its warp ability.
// Warp—{B}, Pay 2 life.
func timelineCuller() *model.OracleCard {
	warp := model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Life: 2}
	return model.Permanent(model.CopiableValues{
		Name: "Timeline Culler", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Drix", "Warlock"), Power: 2, Toughness: 2,
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Cast: func(gs model.View) []model.CastCost {
			costs := model.Warp(warp)(gs)
			if gs.Object(gs.Source()).Zone == model.ZoneGraveyard {
				costs = append(costs, model.CastCost{Name: model.WarpCost, Cost: gs.WithCostEffects(warp)})
			}
			return costs
		},
	})
}
