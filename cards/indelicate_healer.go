package cards

import "mtg-engine/model"

func indelicateHealer() *model.OracleCard {
	thisOrAKlingonOrWarrior := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool { return o.ID == v.Source() || isKlingonOrWarrior(o) })
	return creatureCard(face("Indelicate Healer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(thisOrAKlingonOrWarrior)), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: creatureYouControl()},
					Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
				})
			})).Paragraph(1),
		},
	}))
}
