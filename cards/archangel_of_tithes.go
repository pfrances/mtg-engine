package cards

import "mtg-engine/model"

func archangelOfTithes() *model.OracleCard {
	attacking := func(v model.View) bool { return v.Attacking(v.Source()) }
	return creatureCard(face("Archangel of Tithes", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Condition: sourceUntapped, Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creature()},
				Mod:   model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
			model.Static{Condition: attacking, Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creature()},
				Mod:   model.CantBlockUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
		},
	}))
}
