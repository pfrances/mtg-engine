package cards

import "mtg-engine/model"

func borgScoutSphere() *model.OracleCard {
	return model.Permanent(face("Borg Scout Sphere", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 6, PT: ptBox("Borg Scout Sphere"), Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
		}})...),
	}))
}
