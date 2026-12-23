package cards

import "mtg-engine/model"

func macetailHystrodon() *model.OracleCard {
	return creatureCard(face("Macetail Hystrodon", model.CopiableValues{
		Keywords:  keywords(model.KeywordFirstStrike, model.KeywordHaste),
		Abilities: []model.Ability{model.Cycling(model.Cost{Mana: cost(3)})},
	}))
}
