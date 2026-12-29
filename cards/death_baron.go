package cards

import "mtg-engine/model"

func deathBaron() *model.OracleCard {
	theDead := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool {
		return o.Subtypes.Has("Skeleton") || o.Subtypes.Has(subtypeZombie) && o.ID != v.Source()
	})
	return creatureCard(face("Death Baron", model.CopiableValues{
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: theDead},
			Mods: []model.Mod{
				model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				model.AddKeywords{Keywords: keywords(model.KeywordDeathtouch)},
			},
		}}},
	}))
}
