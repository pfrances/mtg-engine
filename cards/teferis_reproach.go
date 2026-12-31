package cards

import "mtg-engine/model"

func teferisReproach() *model.OracleCard {
	return model.Instant(face("Teferi's Reproach", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
				for _, p := range opponents {
					protected := model.ProtectionFromEverything(model.ThatPlayer(p))
					protected.Rules = append(protected.Rules, model.LifeTotalCantChange(model.ThatPlayer(p))...)
					ctx.Create(model.UntilNextTurnOf(p), protected)
					ctx.PhaseOut(ctx.Permanents(controlledBy(p, nonland()))...)
				}
				ctx.Exile(ctx.Source())
			})},
		},
	}))
}
