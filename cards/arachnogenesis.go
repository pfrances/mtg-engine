package cards

import "mtg-engine/model"

func arachnogenesis() *model.OracleCard {
	return model.Instant(face("Arachnogenesis", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				attackers := 0
				for _, c := range ctx.Permanents(creature()) {
					if p, ok := ctx.PlayerAttackedBy(c); ok && p == ctx.You() {
						attackers++
					}
				}
				ctx.CreateTokens(spiderToken(), attackers)

				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage(
					"Prevent all combat damage that would be dealt this turn by non-Spider creatures.",
					// Read as the damage would be dealt (609.7b): the source is a creature without the subtype then.
					func(v model.View, d model.ProposedDamage) bool {
						source := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), ExcludedSubtypes: model.ListOf("Spider")}
						return d.Combat && source.Matches(v, v.Object(d.Source))
					},
				)}}})
			})},
		},
	}))
}
