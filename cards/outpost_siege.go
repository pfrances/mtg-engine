package cards

import "mtg-engine/model"

func outpostSiege() *model.OracleCard {
	const khans, dragons = "Khans", "Dragons"
	return model.Permanent(face("Outpost Siege", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseWordAsEnters("As this enchantment enters, choose Khans or Dragons.", khans, dragons),
			model.Anchored(khans, model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				exileTopToPlay(ctx, 1, model.UntilEndOfTurn)
			}))),
			model.Anchored(dragons, model.Whenever(model.LeavesTheBattlefield(model.A(creatureYouControl())), model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), 1, targets...)
			}))),
		},
	}))
}
