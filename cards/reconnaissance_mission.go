package cards

import "mtg-engine/model"

func reconnaissanceMission() *model.OracleCard {
	return model.Permanent(face("Reconnaissance Mission", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.A(creatureYouControl()), model.APlayer()), model.Do(mayDrawACard)).Paragraph(1),
			model.Cycling(model.Cost{Mana: cost(2)}),
		},
	}))
}
