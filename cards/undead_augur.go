package cards

import "mtg-engine/model"

func undeadAugur() *model.OracleCard {
	return creatureCard(face("Undead Augur", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(thisOr(youControl(zombie())))), model.Do(func(ctx model.Ctx) {
				youDrawAndLose(ctx, 1)
			})).Paragraph(1),
		},
	}))
}
