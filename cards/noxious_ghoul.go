package cards

import "mtg-engine/model"

func noxiousGhoul() *model.OracleCard {
	return creatureCard(face("Noxious Ghoul", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(thisOr(zombie()))), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(nonZombie(creature()))),
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -1, Toughness: -1})}},
				})
			})).Paragraph(1),
		},
	}))
}
