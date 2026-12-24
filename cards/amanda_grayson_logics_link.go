package cards

import "mtg-engine/model"

func amandaGraysonLogicsLink() *model.OracleCard {
	return creatureCard(face("Amanda Grayson, Logic's Link", model.CopiableValues{
		// Affinity for Vulcans (702.41a).
		Cast: func(v model.View, _ model.Casting, cost model.Cost) model.Cost {
			vulcans := v.Permanents(youControl(model.ObjectFilter{Subtypes: model.ListOf("Vulcan")}))
			return cost.Less(model.Generic(len(vulcans)))
		},
		Abilities: []model.Ability{landfallTwoCounters().Paragraph(2)},
	}))
}
