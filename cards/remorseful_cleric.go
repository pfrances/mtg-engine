package cards

import "mtg-engine/model"

func remorsefulCleric() *model.OracleCard {
	return creatureCard(face("Remorseful Cleric", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeSelf: true},
				Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
					for _, p := range players {
						ctx.Exile(ctx.Graveyard(p, model.ObjectFilter{})...)
					}
				}),
			},
		},
	}))
}
