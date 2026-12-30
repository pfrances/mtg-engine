package cards

import "mtg-engine/model"

func brightspearZealot() *model.OracleCard {
	secondSpell := func(v model.View, _ model.Object) bool { return v.SpellsCast(youControl(model.ObjectFilter{})) >= 2 }
	return creatureCard(face("Brightspear Zealot", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(this(), secondSpell)},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}},
			}},
		},
	}))
}
