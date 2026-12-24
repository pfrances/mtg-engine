package cards

import "mtg-engine/model"

func emergencyRegeneration() *model.OracleCard {
	return model.Instant(face("Emergency Regeneration", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(youControl(artifact()))),
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible)}},
				})
			})},
		},
	}))
}
