// Package cards holds the cards, written against the domain model alone: it doesn't know the engine, and the engine knows none of them.
package cards

import "mtg-engine/model"

const phyrexian, human, druid, goblin = "Phyrexian", "Human", "Druid", "Goblin" // creature types (205.3m) several cards share

// All returns every card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		atraxaPraetorsVoice(),
		breenaTheDemagogue(),
		chromaticLantern(),
		contaminantGrafter(),
		fynnTheFangbearer(),
		goblinChieftain(),
		grizzlyBears(),
		heroicIntervention(),
		humility(),
		metastaticEvangel(),
		necrogenRotpriest(),
		nornsDecree(),
		swordsToPlowshares(),
		thrummingbird(),
		veneratedRotpriest(),
		vishgrazTheDoomhive(),
		voidwingHybrid(),
		vraskasFall(),
		zulaportCutthroat(),
	}
}
