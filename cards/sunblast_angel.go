package cards

import "mtg-engine/model"

func sunblastAngel() *model.OracleCard {
	return creatureCard(face("Sunblast Angel", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), destroyAll(tapped(creature()))).Paragraph(2)},
	}))
}
