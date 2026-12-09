package cards

import "mtg-engine/model"

// Counter target spell. If that spell's mana value was 3 or less, proliferate.
func rejectImperfection() *model.OracleCard {
	return model.Instant(face("Reject Imperfection", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Counter(targets...)
				for _, spell := range targets {
					if ctx.Object(spell).ManaValue() <= 3 { // as it last was (608.2h), X included (202.3e)
						ctx.Proliferate()
					}
				}
			})},
		},
	}))
}
