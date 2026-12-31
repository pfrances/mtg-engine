package cards

import "mtg-engine/model"

func arcaneDenial() *model.OracleCard {
	// TODO(#702, 603.7b): the card says the next turn's upkeep, so a second upkeep of this turn draws too early.
	atTheNextUpkeep := func(ctx model.Ctx, instructions func(model.Ctx)) {
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.Do(instructions)))
	}
	return model.Instant(face("Arcane Denial", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, spell := range targets {
					controller := ctx.Object(spell).Controller
					ctx.Counter(spell)
					atTheNextUpkeep(ctx, func(ctx model.Ctx) {
						ctx.Draw(ctx.ChooseNumber(controller, model.Purpose{Action: model.ActionDraw}, 0, 2), controller)
					})
				}
				atTheNextUpkeep(ctx, drawACard)
			})},
		},
	}))
}
