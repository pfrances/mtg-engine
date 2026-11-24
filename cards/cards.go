// Package cards holds the cards, written against the domain model alone: it doesn't know the engine, and the engine knows none of them.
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
