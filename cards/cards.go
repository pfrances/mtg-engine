// Package cards holds the cards, written against what the engine exports; the engine knows none of them.
package cards

import "mtg-engine/engine"

const phyrexian, human, druid = "Phyrexian", "Human", "Druid" // creature types (205.3m) several cards share

// All returns every card, built anew by each call.
func All() []*engine.OracleCard {
	return []*engine.OracleCard{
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
