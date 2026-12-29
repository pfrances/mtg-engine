package cards

import "mtg-engine/model"

func merchantOfTruth() *model.OracleCard {
	return creatureCard(face("Merchant of Truth", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(nontoken(creatureYouControl()))), model.Do(investigate)).Paragraph(2),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: youControl(model.ObjectFilter{Subtypes: model.ListOf("Clue")})},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Exalted()}},
			}},
		},
	}))
}
