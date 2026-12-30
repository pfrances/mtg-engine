package cards

import "mtg-engine/model"

func dragonspeakerShaman() *model.OracleCard {
	return creatureCard(face("Dragonspeaker Shaman", model.CopiableValues{Abilities: []model.Ability{dragonSpellsCostLess(2)}}))
}
