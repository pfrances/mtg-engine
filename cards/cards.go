package cards

import "mtg-engine/model"

const phyrexian = "Phyrexian" // a creature type (205.3m) several cards share

// All returns every card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		atraxaPraetorsVoice(),
		fynnTheFangbearer(),
		grizzlyBears(),
		nornsDecree(),
		swordsToPlowshares(),
		thrummingbird(),
		voidwingHybrid(),
		zulaportCutthroat(),
	}
}
