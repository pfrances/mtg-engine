package cards

import "mtg-engine/model"

// Whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.
// Whenever this creature enters or attacks, tap target permanent. It doesn't untap during its controller's next untap step.
// (Commander 2014.)
func frostTitan() *model.OracleCard {
	freeze := model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Tap(targets...)
		ctx.Create(model.Next(model.UntilEndOfGame), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.DoesntUntap{}}}})
	})
	return creatureCard(model.CopiableValues{
		Name: "Frost Titan", ManaCost: cost(4, blue, blue),
		Oracle: "Whenever this creature becomes the target of a spell or ability an opponent controls, counter that spell or ability unless its controller pays {2}.\n" +
			"Whenever this creature enters or attacks, tap target permanent. It doesn't untap during its controller's next untap step.",
		Subtypes: model.ListOf("Giant"), Power: 6, Toughness: 6,
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesTheTargetOfSpellOrAbility(model.This(), model.A(model.ObjectFilter{Controller: model.ControllerOpponent})), model.CounterThatUnlessItsControllerPays(cost(2))).Paragraph(1),
			model.Whenever(model.Enters(model.This()), freeze).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), freeze).Paragraph(2),
		},
	})
}
