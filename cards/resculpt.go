package cards

import "mtg-engine/model"

func resculpt() *model.OracleCard {
	return model.Instant(face("Resculpt", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(artifactOrCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				for _, target := range targets {
					token := model.CreatureToken(4, 4, model.NewColors(blue, red), "Elemental")
					ctx.CreateTokensFor(ctx.Object(target).Controller, token, 1) // as it last was (608.2h)
				}
			})},
		},
	}))
}
