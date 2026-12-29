package cards

import "mtg-engine/model"

func wightOfPrecinctSix() *model.OracleCard {
	return creatureCard(face("Wight of Precinct Six", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: this()},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := 0
					for _, p := range v.Opponents() {
						n += len(v.Graveyard(p, nontoken(creature())))
					}
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
		},
	}))
}
