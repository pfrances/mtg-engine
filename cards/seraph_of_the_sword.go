package cards

import "mtg-engine/model"

func seraphOfTheSword() *model.OracleCard {
	return creatureCard(face("Seraph of the Sword", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage(
				"Prevent all combat damage that would be dealt to this creature.",
				func(v model.View, d model.ProposedDamage) bool {
					id, ok := d.To.Object()
					return d.Combat && ok && id == v.Source()
				},
			)}}}},
		},
	}))
}
