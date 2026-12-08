package cards

import "mtg-engine/model"

// Permanents you control gain hexproof and indestructible until end of turn.
func heroicIntervention() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Heroic Intervention", ManaCost: cost(1, green),
		Oracle: "Permanents you control gain hexproof and indestructible until end of turn.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: youControl(model.ObjectFilter{})},
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible)}},
				})
			})},
		},
	})
}
