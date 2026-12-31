package cards

import "mtg-engine/model"

func abominationWorldRavager() *model.OracleCard {
	return creatureCard(face("Abomination, World Ravager", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace, model.KeywordTrample),
		Own:      model.CastRules{Permissions: []model.CastPermission{model.Mayhem(model.Cost{Mana: cost(4, red)})}},
	}))
}
