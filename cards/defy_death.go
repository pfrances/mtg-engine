package cards

import "mtg-engine/model"

func defyDeath() *model.OracleCard {
	return model.Sorcery(face("Defy Death", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
			for _, id := range model.Became(ctx.PutOntoBattlefield(model.Entering{}, cards...)) {
				if angel().Matches(ctx, ctx.Object(id)) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, id)
				}
			}
		})}},
	}))
}
