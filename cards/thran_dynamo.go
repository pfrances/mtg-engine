package cards

import "mtg-engine/model"

func thranDynamo() *model.OracleCard {
	return manaRock("Thran Dynamo", model.AddsMana(model.Mana{model.ColorColorless: 3}))
}
