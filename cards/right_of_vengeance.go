package cards

import "mtg-engine/model"

func rightOfVengeance() *model.OracleCard {
	// "Until end of turn, whenever a creature deals combat damage to you" is a delayed triggered ability with the stated duration "this turn" (603.7b).
	vengeance := model.WheneverThat(model.DealCombatDamage(model.A(creature()), model.You()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
		d, _ := dealt.First()
		ctx.Destroy(d.Source)
		ctx.CreateTokens(klingonWarriorToken(), 1)
	}))
	return model.Instant(face("Right of Vengeance", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.CreateDelayedTriggerThisTurn(vengeance) })},
		},
	}))
}
