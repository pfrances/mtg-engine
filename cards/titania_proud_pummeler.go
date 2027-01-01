package cards

import "mtg-engine/model"

func titaniaProudPummeler() *model.OracleCard {
	return creatureCard(face("Titania, Proud Pummeler", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Melee().Paragraph(2),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: another(creatureYouControl())}, Mods: []model.Mod{model.GrantAbility{Ability: model.Melee()}}}},
		},
	}))
}
