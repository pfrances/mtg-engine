package cards

import "mtg-engine/model"

func warstormSurge() *model.OracleCard {
	itsPower := func(v model.View, it model.ObjectID) int { return v.Object(it).Power }
	return model.Permanent(face("Warstorm Surge", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(creatureYouControl())), itDealsDamageToAnyTarget(itsPower)).Paragraph(1),
		},
	}))
}
