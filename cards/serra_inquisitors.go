package cards

import "mtg-engine/model"

func serraInquisitors() *model.OracleCard {
	blackCreatures := creature()
	blackCreatures.Colors = model.NewColors(black)
	return creatureCard(face("Serra Inquisitors", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BlocksOrBecomesBlocked(model.This(), model.OneOrMore(blackCreatures)), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}}})
			})).Paragraph(1),
		},
	}))
}
