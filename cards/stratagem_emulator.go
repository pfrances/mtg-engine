package cards

import "mtg-engine/model"

func stratagemEmulator() *model.OracleCard {
	return creatureCard(face("Stratagem Emulator", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
				if left, ok := died.First(); ok {
					ctx.CreateTokens(borgToken(), ctx.Object(left.Object).Power) // its power as it last existed (608.2h)
				}
			})).Paragraph(1),
		},
	}))
}
