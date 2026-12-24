package cards

import "mtg-engine/model"

func commanderWilliamRiker() *model.OracleCard {
	return creatureCard(face("Commander William Riker", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance, model.KeywordHaste),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1), Tap: true},
				Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
					ctx.Draw(2, append([]model.PlayerID{ctx.You()}, opponents...)...)
				}),
			},
		},
	}))
}
