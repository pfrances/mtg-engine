package cards

import "mtg-engine/model"

func shuriTheBlackPanther() *model.OracleCard {
	return creatureCard(face("Shuri, the Black Panther", model.CopiableValues{
		Keywords: keywords(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				if artifactsYouControl(ctx) >= 3 {
					drawACard(ctx)
				}
				if artifactsYouControl(ctx) >= 6 {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(ctx.Permanents(creatureYouControl())),
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
					})
				}
			})).Paragraph(2),
		},
	}))
}
