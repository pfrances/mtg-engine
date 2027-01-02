package cards

import "mtg-engine/model"

func sparkDouble() *model.OracleCard {
	return model.Permanent(face("Spark Double", model.CopiableValues{
		Abilities: []model.Ability{model.MayEnterAsCopyWith(
			"You may have this creature enter as a copy of a creature or planeswalker you control, except it enters with an additional +1/+1 counter on it if it's a creature, it enters with an additional loyalty counter on it if it's a planeswalker, and it isn't legendary.",
			youControl(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}),
			nonlegendary,
			func(types model.TypeSet) model.Counters {
				var c model.Counters
				if types.Has(model.CardTypeCreature) {
					c = c.With(model.CounterKindPlusOnePlusOne, 1)
				}
				if types.Has(model.CardTypePlaneswalker) {
					c = c.With(model.CounterKindLoyalty, 1)
				}
				return c
			},
		)},
	}))
}
