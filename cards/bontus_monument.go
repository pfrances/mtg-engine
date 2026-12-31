package cards

import "mtg-engine/model"

func bontusMonument() *model.OracleCard {
	return model.Permanent(face("Bontu's Monument", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, model.CostFilterOf(creatureSpellYouCast(black)))}}}},
			model.Whenever(model.Cast(model.You(), model.A(creature())), model.Do(drainEachOpponent)).Paragraph(2),
		},
	}))
}
