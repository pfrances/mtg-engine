package cards

import "mtg-engine/model"

func imperialHullbreachers() *model.OracleCard {
	return creatureCard(face("Imperial Hullbreachers", model.CopiableValues{
		Keywords:      keywords(model.KeywordFlying),
		OptionalCosts: []model.OptionalCost{model.Squad(cost(2))},
		Abilities: []model.Ability{
			model.SquadCopies().Paragraph(1),
			model.BattleCry().Paragraph(3),
		},
	}))
}
