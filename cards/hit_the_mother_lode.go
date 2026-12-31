package cards

import "mtg-engine/model"

func hitTheMotherLode() *model.OracleCard {
	return model.Sorcery(face("Hit the Mother Lode", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				const discovered = 10
				if value, ok := discover(ctx, discovered); ok && value < discovered {
					ctx.CreateTokensAs(model.Entering{Tapped: true}, model.TreasureToken(), discovered-value)
				}
			})},
		},
	}))
}
