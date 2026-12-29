package cards

import "mtg-engine/model"

func biteDown() *model.OracleCard {
	return model.Instant(face("Bite Down", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(youDontControl(creatureOrPlaneswalker())),
				func(ctx model.Ctx, yours, theirs []model.ObjectID) {
					if len(yours) == 1 && len(theirs) == 1 {
						ctx.Damage(yours[0], ctx.Object(yours[0]).Power, model.RecipientObject(theirs[0]))
					}
				})},
		},
	}))
}
