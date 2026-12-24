package cards

import "mtg-engine/model"

func teferisProtection() *model.OracleCard {
	return model.Instant(face("Teferi's Protection", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				protected := model.ProtectionFromEverything(model.You())
				protected.Rules = append(protected.Rules, model.LifeTotalCantChange(model.You())...)
				ctx.Create(model.UntilYourNextTurn, protected)
				ctx.PhaseOut(ctx.Permanents(youControl(model.ObjectFilter{}))...)
				ctx.Exile(ctx.Source())
			})},
		},
	}))
}
