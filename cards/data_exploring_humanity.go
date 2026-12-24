package cards

import "mtg-engine/model"

func dataExploringHumanity() *model.OracleCard {
	return creatureCard(face("Data, Exploring Humanity", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) { discover(ctx, 4) })).Paragraph(1),
		},
	}))
}
