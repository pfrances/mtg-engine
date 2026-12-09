package cards

import "mtg-engine/model"

// Tap up to two target creatures. Those creatures don't untap during their controller's next untap step.
func frostBreath() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Frost Breath", ManaCost: cost(2, blue),
		Oracle: "Tap up to two target creatures. Those creatures don't untap during their controller's next untap step.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Tap(targets...)
				ctx.Create(model.Next(model.UntilEndOfGame), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.DoesntUntap{}}}})
			})},
		},
	})
}
