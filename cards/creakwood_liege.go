package cards

import "mtg-engine/model"

func creakwoodLiege() *model.OracleCard {
	boost := func(c model.Color) model.Ability {
		f := another(creatureYouControl())
		f.Colors = model.NewColors(c)
		return model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: f},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
		}}
	}
	return model.Permanent(face("Creakwood Liege", model.CopiableValues{
		Abilities: []model.Ability{
			boost(black),
			boost(green),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{}) {
					ctx.CreateTokens(model.CreatureToken(1, 1, model.NewColors(black, green), "Worm"), 1)
				}
			})).Paragraph(3),
		},
	}))
}
