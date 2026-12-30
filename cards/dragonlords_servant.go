package cards

import "mtg-engine/model"

func dragonlordsServant() *model.OracleCard {
	return creatureCard(face("Dragonlord's Servant", model.CopiableValues{Abilities: []model.Ability{dragonSpellsCostLess(1)}}))
}
