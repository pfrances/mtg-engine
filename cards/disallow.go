package cards

import "mtg-engine/model"

func disallow() *model.OracleCard {
	return model.Instant(face("Disallow", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.Or(model.TargetSpell(model.ObjectFilter{}), model.TargetAbility(model.ObjectFilter{})),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })},
		},
	}))
}
