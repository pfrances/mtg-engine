package cards

import "mtg-engine/model"

func waveGoodbye() *model.OracleCard {
	return model.Sorcery(face("Wave Goodbye", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Permanents(where(creature(), func(_ model.View, o model.Object) bool {
					return o.Counters.Of(model.CounterKindPlusOnePlusOne) == 0
				}))...)
			})},
		},
	}))
}
