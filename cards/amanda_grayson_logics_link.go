package cards

import "mtg-engine/model"

func amandaGraysonLogicsLink() *model.OracleCard {
	return creatureCard(face("Amanda Grayson, Logic's Link", model.CopiableValues{
		Cast:      affinityFor(model.ObjectFilter{Subtypes: model.ListOf("Vulcan")}),
		Abilities: []model.Ability{landfallTwoCounters().Paragraph(2)},
	}))
}
