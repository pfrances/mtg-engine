package cards

import "mtg-engine/model"

func overlordOfTheMistmoors() *model.OracleCard {
	impending, abilities := model.Impending(4, model.Cost{Mana: cost(2, model.ColorWhite, model.ColorWhite)}, 1)
	raiseTwo := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(flyingInsectToken(), 2) })
	return creatureCard(face("Overlord of the Mistmoors", model.CopiableValues{
		AlternativeCosts: []model.AlternativeCost{impending},
		Abilities: append(abilities,
			model.Whenever(model.Enters(model.This()), raiseTwo).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), raiseTwo).Paragraph(2),
		),
	}))
}

// flyingInsectToken is the 2/1 white Insect creature token with flying.
func flyingInsectToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Insect Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Insect"),
		Power: 2, Toughness: 1, ColorIndicator: model.NewColors(model.ColorWhite), Keywords: keywords(model.KeywordFlying),
	})
}
