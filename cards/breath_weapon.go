package cards

import "mtg-engine/model"

func breathWeapon() *model.OracleCard {
	nonDragon := creature()
	nonDragon.ExcludedSubtypes = model.ListOf(subtypeDragon)
	return model.Instant(face("Breath Weapon", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 2, model.RecipientObjects(ctx.Permanents(nonDragon)...)...)
			})},
		},
	}))
}
