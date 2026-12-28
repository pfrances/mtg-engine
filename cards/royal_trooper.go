package cards

import "mtg-engine/model"

func royalTrooper() *model.OracleCard {
	return creatureCard(face("Royal Trooper", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Blocks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}}})
			})).Paragraph(1),
		},
	}))
}
