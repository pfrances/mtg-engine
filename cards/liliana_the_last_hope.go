package cards

import "mtg-engine/model"

func lilianaTheLastHope() *model.OracleCard {
	return model.Permanent(face("Liliana, the Last Hope", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.On(model.UpTo(1, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -2, Toughness: -1})}}})
			})),
			model.LoyaltyAbility(-2, model.Do(func(ctx model.Ctx) {
				ctx.Mill(2, ctx.You())
				if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), creature())); ok {
					ctx.ReturnToHand(card)
				}
			})),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), lilianaTheLastHopeEmblem()) })),
		},
	}))
}

func lilianaTheLastHopeEmblem() model.Emblem {
	const text = "At the beginning of your end step, create X 2/2 black Zombie creature tokens, where X is two plus the number of Zombies you control."
	return model.NewEmblem(text, model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		zombies := ctx.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Zombie"), Controller: model.You()})
		ctx.CreateTokens(zombieToken(), 2+len(zombies))
	})).Paragraph(1))
}
