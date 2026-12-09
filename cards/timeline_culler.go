package cards

import "mtg-engine/model"

func timelineCuller() *model.OracleCard {
	return model.Permanent(face("Timeline Culler", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Own: model.CastRules{Permissions: []model.CastPermission{
			model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, Life: 2}),
			model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWarp),
		}},
	}))
}
