package cards

import "mtg-engine/model"

func unnaturalGrowth() *model.OracleCard {
	return model.Permanent(face("Unnatural Growth", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.APlayer(), model.StepBeginningOfCombat), model.Do(func(ctx model.Ctx) {
				for _, id := range ctx.Permanents(creatureYouControl()) {
					o := ctx.Object(id) // doubling is +X/+Y of what it has as the effect begins (701.10b)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{
						model.ModifyPT{PT: model.Fixed(model.PT{Power: o.Power, Toughness: o.Toughness})},
					}})
				}
			})).Paragraph(1),
		},
	}))
}
