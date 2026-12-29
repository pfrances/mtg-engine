package cards

import "mtg-engine/model"

func headlessRider() *model.OracleCard {
	return creatureCard(face("Headless Rider", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(thisOr(nontoken(youControl(zombie()))))), model.Do(createAZombie)).Paragraph(1),
		},
	}))
}
