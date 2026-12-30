package cards

import "mtg-engine/model"

func angelOfVitality() *model.OracleCard {
	enoughLife := func(v model.View, _ model.Object) bool { return v.Life(v.You()) >= 25 }
	return creatureCard(face("Angel of Vitality", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeGain]{
				Text:    "If you would gain life, you gain that much life plus 1 instead.",
				Applies: func(v model.View, e model.ProposedLifeGain) bool { return e.Player == v.You() },
				Modify: func(_ model.Replacing, e model.ProposedLifeGain) model.ProposedLifeGain {
					e.Amount++
					return e
				},
			}}}}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(this(), enoughLife)},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	}))
}
