package cards

import "mtg-engine/model"

func silence() *model.OracleCard {
	return model.Instant(face("Silence", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
					Mod: model.CastProhibition{Spells: yourOpponentCasts, Text: "Your opponents can't cast spells this turn."},
				}}})
			})},
		},
	}))
}
