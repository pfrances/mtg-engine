package cards

import "mtg-engine/model"

func khenraEternal() *model.OracleCard {
	return creatureCard(face("Khenra Eternal", model.CopiableValues{
		Abilities: []model.Ability{model.Afflict(1).Paragraph(1)},
	}))
}
