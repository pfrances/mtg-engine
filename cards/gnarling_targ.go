package cards

import "mtg-engine/model"

func gnarlingTarg() *model.OracleCard {
	return creatureCard(face("Gnarling Targ", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: klingonOrWarrior(youControl(model.ObjectFilter{}))},
					Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})},
						model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
					},
				})
			})).Paragraph(2),
		},
	}))
}
