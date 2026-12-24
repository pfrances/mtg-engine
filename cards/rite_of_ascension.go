package cards

import "mtg-engine/model"

func riteOfAscension() *model.OracleCard {
	return model.Permanent(face("Rite of Ascension", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokensAs(model.Entering{Tapped: true, Attacking: true}, klingonWarriorToken(), opponentsAttacked(ctx))
			})).Paragraph(1),
		},
	}))
}
