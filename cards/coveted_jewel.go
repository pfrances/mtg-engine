package cards

import "mtg-engine/model"

func covetedJewel() *model.OracleCard {
	// The key is the opponent, and the members their creatures that attack you and aren't blocked.
	opponentGetsThrough := model.InGroups(func(v model.View, e model.BecameUnblocked) (model.PlayerID, model.ObjectID, bool) {
		controller := v.Object(e.Attacker).Controller
		attacked, ok := v.Attacked(e.Attacker)
		return controller, e.Attacker, ok && controller != v.You() && attacked.Is(v.You())
	})
	return model.Permanent(face("Coveted Jewel", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(3, ctx.You()) })).Paragraph(1),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: func(model.View) int { return 3 }},
			model.WheneverThat(opponentGetsThrough, func(through model.Group[model.PlayerID, model.ObjectID]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					ctx.Draw(3, through.Key)
					ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.PlayerGainsControl{Player: through.Key}}})
					ctx.Untap(ctx.Source())
				})
			}).Paragraph(3),
		},
	}))
}
