package cards

import "mtg-engine/model"

func class4TacticalCube() *model.OracleCard {
	return model.Permanent(face("Class-4 Tactical Cube", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(borgToken(), 2) })).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 7, Keywords: keywords(model.KeywordFlying), PT: ptBox("Class-4 Tactical Cube"), Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		}})...),
	}))
}
