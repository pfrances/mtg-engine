package cards

import "mtg-engine/model"

func segovianAngel() *model.OracleCard {
	return creatureCard(face("Segovian Angel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
	}))
}
