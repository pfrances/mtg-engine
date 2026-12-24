package cards

import "mtg-engine/model"

func onTheShouldersOfGiants() *model.OracleCard {
	historicCreature := where(creature(), func(_ model.View, o model.Object) bool { return historic(o) })
	return model.Permanent(face("On the Shoulders of Giants", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: youControl(historicCreature)},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFlying)}},
			}},
		},
	}))
}
