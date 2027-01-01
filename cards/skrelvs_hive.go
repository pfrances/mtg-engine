package cards

import "mtg-engine/model"

func skrelvsHive() *model.OracleCard {
	return model.Permanent(face("Skrelv's Hive", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.You())
				ctx.CreateTokens(phyrexianMiteToken(), 1)
			})).Paragraph(1),
			model.Static{Condition: corrupted, Effect: model.Continuous{
				Objects: model.Matching{Filter: withToxic(creatureYouControl())},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
			}},
		},
	}))
}
