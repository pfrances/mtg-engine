package cards

import "mtg-engine/model"

func historyOfBenalia() *model.OracleCard {
	knight := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(benaliaKnightToken(), 1) })
	return model.Permanent(face("History of Benalia", model.CopiableValues{
		Abilities: []model.Ability{
			model.Chapter(1, knight).Paragraph(2),
			model.Chapter(2, knight).Paragraph(2),
			model.Chapter(3, model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: youControl(model.ObjectFilter{Subtypes: model.ListOf("Knight")})},
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 1})}},
				})
			})).Paragraph(3),
		},
	}))
}

func benaliaKnightToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Knight Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Knight"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorWhite), Keywords: model.NewKeywordSet(model.KeywordVigilance),
	})
}
