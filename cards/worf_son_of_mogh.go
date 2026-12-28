package cards

import "mtg-engine/model"

func worfSonOfMogh() *model.OracleCard {
	return creatureCard(face("Worf, Son of Mogh", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Officer")}))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(officerToken(), 1) })).Paragraph(3),
		},
	}))
}

func officerToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Officer Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Officer"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorRed),
	})
}
