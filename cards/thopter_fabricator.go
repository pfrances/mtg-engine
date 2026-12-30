package cards

import "mtg-engine/model"

func thopterFabricator() *model.OracleCard {
	return model.Permanent(face("Thopter Fabricator", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(createAThopter)).Paragraph(2),
			model.Crew(2),
		},
	}))
}
