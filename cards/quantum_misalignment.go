package cards

import "mtg-engine/model"

func quantumMisalignment() *model.OracleCard {
	return model.Sorcery(face("Quantum Misalignment", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordRebound),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					ctx.CreateTokenCopies(target, func(v *model.CopiableValues) { v.Supertypes &^= model.NewSupertypeSet(model.SupertypeLegendary) })
				}
			})},
		},
	}))
}
