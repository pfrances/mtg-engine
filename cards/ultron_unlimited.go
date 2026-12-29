package cards

import "mtg-engine/model"

func ultronUnlimited() *model.OracleCard {
	return creatureCard(face("Ultron, Unlimited", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(thisConnives)).Paragraph(2),
			model.Whenever(model.Connives(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(1)) { // "If you do" (118.12)
					ctx.CreateTokens(robotVillainToken(), 1)
				}
			})).Paragraph(3),
		},
	}))
}

func robotVillainToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Robot Villain Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Robot", subtypeVillain),
		Power: 2, Toughness: 2,
	})
}
