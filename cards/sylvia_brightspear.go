package cards

import "mtg-engine/model"

func sylviaBrightspear() *model.OracleCard {
	return creatureCard(face("Sylvia Brightspear", model.CopiableValues{
		Keywords: keywords(model.KeywordDoubleStrike),
		Partners: []model.PartnerAbility{model.PartnerWith("Khorvath Brightflame")},
		Abilities: []model.Ability{
			partnerWithSearch("Khorvath Brightflame").Paragraph(1),
			model.Static{Effect: teamControls(subtypeDragon, keywords(model.KeywordDoubleStrike))},
		},
	}))
}
