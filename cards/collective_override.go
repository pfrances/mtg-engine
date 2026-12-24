package cards

import "mtg-engine/model"

func collectiveOverride() *model.OracleCard {
	attackers := func(ctx model.Ctx) int { return len(ctx.Permanents(attackingCreature())) }
	return model.Instant(face("Collective Override", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(1, func(v model.View) int {
				if len(v.Permanents(commanderYouControl())) > 0 {
					return 2
				}
				return 1
			},
				model.NewMode("Create a 1/1 colorless Borg artifact creature token for each attacking creature.", model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(borgToken(), attackers(ctx))
				})),
				model.NewMode("Draw a card for each attacking creature.", model.Do(func(ctx model.Ctx) {
					ctx.Draw(attackers(ctx), ctx.You())
				})),
			)},
		},
	}))
}
