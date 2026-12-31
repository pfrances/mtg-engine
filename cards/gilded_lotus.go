package cards

import "mtg-engine/model"

func gildedLotus() *model.OracleCard {
	return manaRock("Gilded Lotus", model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: func(model.View) int { return 3 }})
}
