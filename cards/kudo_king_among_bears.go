package cards

import "mtg-engine/model"

func kudoKingAmongBears() *model.OracleCard {
	return creatureCard(face("Kudo, King Among Bears", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(creature())},
				Mods:    []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}, model.AddSubtypes{Subtypes: model.ListOf("Bear")}},
			}},
		},
	}))
}
