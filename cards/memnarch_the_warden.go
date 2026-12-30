package cards

import "mtg-engine/model"

func memnarchTheWarden() *model.OracleCard {
	return creatureCard(face("Memnarch, the Warden", model.CopiableValues{
		Keywords: keywords(model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(myrToken(), 2) })).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Draw(artifactsYouControl(ctx), ctx.You())
			})).Paragraph(3),
		},
	}))
}

// myrToken is a "1/1 colorless Myr artifact creature token".
func myrToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Myr Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Myr"),
		Power: 1, Toughness: 1,
	})
}
