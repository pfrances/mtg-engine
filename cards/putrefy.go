package cards

import "mtg-engine/model"

func putrefy() *model.OracleCard {
	return model.Instant(face("Putrefy", model.CopiableValues{
		Abilities: []model.Ability{
			// That the permanent can't be regenerated says nothing here, as the engine has no regeneration (701.19).
			model.SpellAbility{Effect: model.On(model.TargetPermanent(artifactOrCreature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})},
		},
	}))
}
