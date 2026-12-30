package cards

import "mtg-engine/model"

func angelOfFinality() *model.OracleCard {
	return creatureCard(face("Angel of Finality", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), exileTargetPlayersGraveyard()).Paragraph(2)},
	}))
}
