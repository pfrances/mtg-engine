package cards

import "mtg-engine/model"

// When this creature enters, create a Lander token. (It's an artifact with "{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.").
func galacticWayfarer() *model.OracleCard {
	return model.Permanent(face("Galactic Wayfarer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(createLander)).Paragraph(1),
		},
	}))
}
