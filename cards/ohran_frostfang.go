package cards

import "mtg-engine/model"

func ohranFrostfang() *model.OracleCard {
	return model.Permanent(face("Ohran Frostfang", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: youControl(attackingCreature())},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordDeathtouch)}},
			}},
			model.Whenever(model.DealCombatDamage(model.A(creatureYouControl()), model.APlayer()), model.Do(drawACard)).Paragraph(2),
		},
	}))
}
