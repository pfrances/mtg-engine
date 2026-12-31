package cards

import "mtg-engine/model"

func archangelOfTithes() *model.OracleCard {
	untapped := func(v model.View, _ model.Object) bool { return !v.Object(v.Source()).Tapped }
	attacking := func(v model.View, _ model.Object) bool { return v.Attacking(v.Source()) }
	return creatureCard(face("Archangel of Tithes", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: where(creature(), untapped)},
				Mod:   model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: where(creature(), attacking)},
				Mod:   model.CantBlockUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
		},
	}))
}
