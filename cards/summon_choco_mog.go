package cards

import "mtg-engine/model"

func summonChocoMog() *model.OracleCard {
	stampede := model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{
			Objects: model.Matching{Filter: another(creatureYouControl())},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
		})
	})
	return model.Permanent(face("Summon: Choco/Mog", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, stampede).Paragraph(2),
			model.Chapter(2, stampede).Paragraph(2),
			model.Chapter(3, stampede).Paragraph(2),
			model.Chapter(4, stampede).Paragraph(2),
		},
	}))
}
