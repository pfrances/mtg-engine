package cards

import "mtg-engine/model"

func stonespeakerCrystal() *model.OracleCard {
	anyNumberOfPlayers := model.UpTo(func(v model.View) int { return len(v.Players()) }, model.TargetAPlayer())
	return model.Permanent(face("Stonespeaker Crystal", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 2}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true},
				Effect: model.On(anyNumberOfPlayers, func(ctx model.Ctx, players []model.PlayerID) {
					var graveyards []model.ObjectID
					for _, p := range players {
						graveyards = append(graveyards, ctx.Graveyard(p, model.ObjectFilter{})...)
					}
					ctx.Exile(graveyards...)
					ctx.Draw(1, ctx.You())
				}),
			},
		},
	}))
}
