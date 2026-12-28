package cards

import "mtg-engine/model"

func lieutenantHikaruSulu() *model.OracleCard {
	explore := model.Do(func(ctx model.Ctx) { ctx.Explore(ctx.Source()) })
	return creatureCard(face("Lieutenant Hikaru Sulu", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BecomesTapped(model.This()), explore).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2, model.ColorBlue)},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}}})
				}),
			},
		},
	}))
}
