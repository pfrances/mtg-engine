package cards

import "mtg-engine/model"

func goForTheThroat() *model.OracleCard {
	return model.Instant(face("Go for the Throat", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(nonartifact(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
		})}},
	}))
}
