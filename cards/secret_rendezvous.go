package cards

import "mtg-engine/model"

func secretRendezvous() *model.OracleCard {
	return model.Sorcery(face("Secret Rendezvous", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
			ctx.Draw(3, append([]model.PlayerID{ctx.You()}, opponents...)...)
		})}},
	}))
}
