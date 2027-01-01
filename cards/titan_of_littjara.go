package cards

import "mtg-engine/model"

func titanOfLittjara() *model.OracleCard {
	study := model.Do(func(ctx model.Ctx) {
		titan := ctx.Object(ctx.Source()).Subtypes
		n := 0
		for _, id := range ctx.Permanents(another(creatureYouControl())) {
			if model.ShareCreatureType(titan, ctx.Object(id).Subtypes) {
				n++
			}
		}
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionDraw}) {
			ctx.Draw(n, ctx.You())
			ctx.Discard(model.Discarding{N: 1}, ctx.You())
		}
	})
	return creatureCard(face("Titan of Littjara", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters("As this creature enters, choose a creature type."),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.AddChosenType{}}}},
			model.Whenever(model.Enters(model.This()), study).Paragraph(3),
			model.Whenever(model.Attacks(model.This()), study).Paragraph(3),
		},
	}))
}
