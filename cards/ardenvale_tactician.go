package cards

import "mtg-engine/model"

func ardenvaleTactician() *model.OracleCard {
	tactician := model.Permanent(face("Ardenvale Tactician", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
	}))
	swoop := model.Instant(face("Dizzying Swoop", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Tap(targets...)
			})},
		},
	}))
	return model.Adventurer(tactician, swoop)
}
