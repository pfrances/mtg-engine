package cards

import "mtg-engine/model"

func launchMishap() *model.OracleCard {
	return model.Instant(face("Launch Mishap", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetSpell(creatureOrPlaneswalker()), func(ctx model.Ctx, spells []model.ObjectID) {
			ctx.Counter(spells...)
			createAThopter(ctx)
		})}},
	}))
}
