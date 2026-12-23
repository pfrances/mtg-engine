package cards

import "mtg-engine/model"

func blackKnight() *model.OracleCard {
	return creatureCard(face("Black Knight", model.CopiableValues{
		Keywords:  keywords(model.KeywordFirstStrike),
		Abilities: []model.Ability{protectionFromColor(model.ColorWhite)},
	}))
}
