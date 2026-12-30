package cards

import "mtg-engine/model"

func syntheticDestiny() *model.OracleCard {
	return model.Instant(face("Synthetic Destiny", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			exiled := exileYourCreatures(ctx)
			ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEnd), model.Do(func(ctx model.Ctx) {
				putThatManyCreatureCardsOntoTheBattlefield(ctx, exiled)
			})))
		})}},
	}))
}
