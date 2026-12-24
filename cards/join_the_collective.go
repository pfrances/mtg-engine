package cards

import "mtg-engine/model"

func joinTheCollective() *model.OracleCard {
	return model.Sorcery(face("Join the Collective", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				nonartifacts := 0
				for _, left := range ctx.Destroy(ctx.Permanents(creature())...) {
					if !ctx.Object(left.Object).Types.Has(model.CardTypeArtifact) {
						nonartifacts++
					}
				}
				ctx.CreateTokens(borgToken(), nonartifacts)
			})},
		},
	}))
}
