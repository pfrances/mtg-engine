package cards

import "mtg-engine/model"

func whirlerRogue() *model.OracleCard {
	artifacts := youControl(artifact())
	return creatureCard(face("Whirler Rogue", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(thopterToken(), 2) })).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{TapUntapped: model.NamedCost{N: 2, Filter: &artifacts}},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}}})
				}),
			},
		},
	}))
}
