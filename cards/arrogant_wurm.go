package cards

import "mtg-engine/model"

func arrogantWurm() *model.OracleCard {
	return creatureCard(face("Arrogant Wurm", model.CopiableValues{
		Keywords:  keywords(model.KeywordTrample),
		Abilities: model.Madness(model.Cost{Mana: cost(2, model.ColorGreen)}, 2),
	}))
}
