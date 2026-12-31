package cards

import "mtg-engine/model"

func lieutenantNyotaUhura() *model.OracleCard {
	return creatureCard(face("Lieutenant Nyota Uhura", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4), Tap: true},
				Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, players []model.PlayerID) {
					for _, p := range players {
						x := differentlyNamed(ctx, ctx.Permanents(youControl(land())))
						exiled := model.Became(ctx.ExileTop(x, p))
						ctx.MayCastOneWithoutPaying(exiled, model.InstantOrSorcery, model.AtLeast(0))
						ctx.PutIntoLibrary(onTheBottomInARandomOrder(), exiled...) // the rest: the one cast is no longer that object (400.7)
					}
				}),
			},
		},
	}))
}
