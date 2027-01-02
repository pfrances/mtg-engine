package cards

import "mtg-engine/model"

func persist() *model.OracleCard {
	nonlegendary := creature()
	nonlegendary.ExcludedSupertypes = model.NewSupertypeSet(model.SupertypeLegendary)
	return model.Sorcery(face("Persist", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(nonlegendary)), func(ctx model.Ctx, cards []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{Counters: model.CountersOf(model.CounterKindMinusOneMinusOne, 1)}, cards...)
			})},
		},
	}))
}
