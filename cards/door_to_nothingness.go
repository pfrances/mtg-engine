package cards

import "mtg-engine/model"

func doorToNothingness() *model.OracleCard {
	return model.Permanent(face("Door to Nothingness", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana: cost(0, white, white, blue, blue, black, black, red, red, green, green),
					Tap:  true, SacrificeSelf: true,
				},
				Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) { ctx.LoseGame(targets...) }),
			},
		},
	}))
}
