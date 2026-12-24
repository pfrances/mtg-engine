package cards

import "mtg-engine/model"

func jefferiesTube() *model.OracleCard {
	return model.Permanent(face("Jefferies Tube", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(model.TargetPermanent(artifact()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutCounters(model.CounterKindCharge, 2, targets...)
				}),
			},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(3), Tap: true},
				Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}}})
				}),
			},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(4), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					if land, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), land())); ok {
						ctx.PutOntoBattlefield(model.Entering{Tapped: true}, land)
					}
				}),
			},
		},
	}))
}
