package cards

import "mtg-engine/model"

func warMachineAvengingArsenal() *model.OracleCard {
	return creatureCard(face("War Machine, Avenging Arsenal", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				gainUntilEndOfTurn(ctx, model.KeywordDoubleStrike, ctx.Permanents(modified(youControl(attackingCreature())))...)
			})).Paragraph(2),
		},
	}))
}
