package cards

import "mtg-engine/model"

func pantherHabit() *model.OracleCard {
	return model.Permanent(face("Panther Habit", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamageAndThen(
				"If equipped creature would be dealt damage, prevent that damage and put that many +1/+1 counters on it.",
				func(v model.View, d model.ProposedDamage) bool {
					id, ok := d.To.Object()
					return ok && id == v.Object(v.Source()).AttachedTo
				},
				func(a model.AdditionalEffect, to model.Recipient, prevented int) {
					id, _ := to.Object()
					a.PutCounters(model.CounterKindPlusOnePlusOne, prevented, id)
				},
			)}}}},
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
