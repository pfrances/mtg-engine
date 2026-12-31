package cards

import "mtg-engine/model"

func deepAnalysis() *model.OracleCard {
	return model.Sorcery(face("Deep Analysis", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(1, blue), Life: 3})}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) { ctx.Draw(2, targets...) })},
		},
	}))
}
