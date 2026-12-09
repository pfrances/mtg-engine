package cards

import "mtg-engine/model"

// First strike
// Noncreature spells cost {1} more to cast.
func thaliaGuardianOfThraben() *model.OracleCard {
	return model.Permanent(face("Thalia, Guardian of Thraben", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(1, func(_ model.View, c model.Casting) bool { return !c.Spell.Types.Has(model.CardTypeCreature) })}}}},
		},
	}))
}
