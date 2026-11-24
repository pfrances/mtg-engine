package cards

import "mtg-engine/model"

const phyrexian, human, druid = "Phyrexian", "Human", "Druid" // creature types (205.3m) several cards share

// All returns every card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		atraxaPraetorsVoice(),
		breenaTheDemagogue(),
		contaminantGrafter(),
		fynnTheFangbearer(),
		grizzlyBears(),
		metastaticEvangel(),
		nornsDecree(),
		swordsToPlowshares(),
		thrummingbird(),
		veneratedRotpriest(),
		voidwingHybrid(),
		vraskasFall(),
		zulaportCutthroat(),
	}
}
