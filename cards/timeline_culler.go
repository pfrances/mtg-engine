package cards

import "mtg-engine/model"

// Haste
// You may cast this card from your graveyard using its warp ability.
// Warp—{B}, Pay 2 life.
func timelineCuller() *model.OracleCard {
	return model.Permanent(face("Timeline Culler", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Own: model.CastRules{Permissions: []model.CastPermission{
			model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Life: 2}),
			model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWarp),
		}},
	}))
}
