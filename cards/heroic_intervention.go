package cards

import "mtg-engine/model"

func heroicIntervention() *model.OracleCard {
	return model.Instant(face("Heroic Intervention", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: youControl(model.ObjectFilter{})},
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible)}},
				})
			})},
		},
	}))
}
