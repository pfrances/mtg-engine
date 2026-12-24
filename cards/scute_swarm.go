package cards

import "mtg-engine/model"

func scuteSwarm() *model.OracleCard {
	return creatureCard(face("Scute Swarm", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(func(ctx model.Ctx) {
				if len(ctx.Permanents(youControl(land()))) >= 6 {
					ctx.CreateTokenCopies(ctx.Source(), nil)
					return
				}
				ctx.CreateTokens(insectToken(), 1)
			})).Paragraph(1),
		},
	}))
}

// insectToken is the 1/1 green Insect creature token.
func insectToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Insect Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Insect"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorGreen),
	})
}
