package cards

import "mtg-engine/model"

func ramThrough() *model.OracleCard {
	return model.Instant(face("Ram Through", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(youDontControl(creature())),
				func(ctx model.Ctx, yours, theirs []model.ObjectID) {
					if len(yours) != 1 || len(theirs) != 1 {
						return
					}
					source, target := ctx.Object(yours[0]), ctx.Object(theirs[0])
					if source.Keywords.Has(model.KeywordTrample) {
						ctx.DamageWithExcess(source.ID, source.Power, target.ID, model.RecipientPlayer(target.Controller))
						return
					}
					ctx.Damage(source.ID, source.Power, model.RecipientObject(target.ID))
				})},
		},
	}))
}
