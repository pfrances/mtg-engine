package cards

import "mtg-engine/model"

func angelicFieldMarshal() *model.OracleCard {
	return creatureCard(face("Angelic Field Marshal", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			// "As long as you control your commander": one you own (903.3).
			model.Static{Condition: youControlYourCommander, Effect: model.Continuous{
				Objects: model.Matching{Filter: this()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
			model.Static{Condition: youControlYourCommander, Effect: model.Continuous{
				Objects: model.Matching{Filter: creatureYouControl()},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordVigilance)}},
			}},
		},
	}))
}
