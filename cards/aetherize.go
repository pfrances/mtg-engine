package cards

import "mtg-engine/model"

func aetherize() *model.OracleCard {
	return model.Instant(face("Aetherize", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.ReturnToHand(ctx.Permanents(attackingCreature())...) })}},
	}))
}
