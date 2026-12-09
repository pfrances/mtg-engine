package cards

import "mtg-engine/model"

func frostTitan() *model.OracleCard {
	freeze := model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Tap(targets...)
		ctx.Create(model.Next(model.UntilEndOfGame), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.DoesntUntap{}}}})
	})
	return creatureCard(face("Frost Titan", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesTheTargetOfSpellOrAbility(model.This(), model.A(model.ObjectFilter{Controller: model.AnOpponent()})), model.CounterThatUnlessItsControllerPays(cost(2))).Paragraph(1),
			model.Whenever(model.Enters(model.This()), freeze).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), freeze).Paragraph(2),
		},
	}))
}
