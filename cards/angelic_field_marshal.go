package cards

import "mtg-engine/model"

func angelicFieldMarshal() *model.OracleCard {
	// "As long as you control your commander": one you own (903.3).
	lieutenant := func(v model.View, _ model.Object) bool { return youControlYourCommander(v) }
	return creatureCard(face("Angelic Field Marshal", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(this(), lieutenant)},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(creatureYouControl(), lieutenant)},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordVigilance)}},
			}},
		},
	}))
}
