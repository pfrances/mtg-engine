package cards

import "mtg-engine/model"

func eerieInterference() *model.OracleCard {
	return model.Instant(face("Eerie Interference", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage(
					"Prevent all damage that would be dealt to you and creatures you control this turn by creatures.",
					// Read as the damage would be dealt (609.7b): a creature you control then, whose source is a creature then.
					func(v model.View, d model.ProposedDamage) bool {
						if !creature().Matches(v, v.Object(d.Source)) {
							return false
						}
						if id, ok := d.To.Object(); ok {
							return youControl(creature()).Matches(v, v.Object(id))
						}
						return d.To.Is(v.You())
					},
				)}}})
			})},
		},
	}))
}
