package cards

import "mtg-engine/model"

func indelicateHealer() *model.OracleCard {
	return creatureCard(face("Indelicate Healer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(thisOr(youControl(klingonOrWarrior(model.ObjectFilter{}))))), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: creatureYouControl()},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
				})
			})).Paragraph(1),
		},
	}))
}
