package cards

import "mtg-engine/model"

func tribbleCluster() *model.OracleCard {
	grow := model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })
	multiply := model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
		if left, ok := died.First(); ok {
			ctx.CreateTokens(tribbleToken(), ctx.Object(left.Object).Power) // its power as it last was (608.2h)
		}
	})
	return creatureCard(face("Tribble Cluster", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat), grow).Paragraph(1),
			model.WheneverThat(model.Dies(model.This()), multiply).Paragraph(2),
		},
	}))
}

// tribbleToken is "1/1 white Tribble creature token with "This token can't block"".
func tribbleToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), "Tribble").WithAbilities("", cantBlock())
}
