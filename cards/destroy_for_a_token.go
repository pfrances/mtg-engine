package cards

import "mtg-engine/model"

// destroysAndGivesAToken returns the instant "Destroy target [f]. Its controller creates [a token].", which they create even if it isn't destroyed.
func destroysAndGivesAToken(name string, f model.ObjectFilter, token *model.OracleCard) *model.OracleCard {
	return model.Instant(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(f), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				for _, target := range targets {
					ctx.CreateTokensFor(ctx.Object(target).Controller, token, 1) // as it last was (608.2h)
				}
			})},
		},
	}))
}
