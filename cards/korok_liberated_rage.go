package cards

import "mtg-engine/model"

func korokLiberatedRage() *model.OracleCard {
	return creatureCard(face("Korok, Liberated Rage", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				x := opponentsAttacked(ctx)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(creatureYouControl())), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: x, Toughness: x})}},
				})
			})).Paragraph(1),
		},
	}))
}
