package cards

import "mtg-engine/model"

func skrelvsHive() *model.OracleCard {
	toxicCreaturesWhileCorrupted := where(withToxic(creatureYouControl()), func(v model.View, _ model.Object) bool { return corrupted(v) })
	return model.Permanent(face("Skrelv's Hive", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.You())
				ctx.CreateTokens(phyrexianMiteToken(), 1)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: toxicCreaturesWhileCorrupted},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
			}},
		},
	}))
}
