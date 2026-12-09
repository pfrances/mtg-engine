package cards

import "mtg-engine/model"

func frostBreath() *model.OracleCard {
	return model.Instant(face("Frost Breath", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Tap(targets...)
				ctx.Create(model.Next(model.UntilEndOfGame), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.DoesntUntap{}}}})
			})},
		},
	}))
}
