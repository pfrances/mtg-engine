package cards

import "mtg-engine/model"

func humility() *model.OracleCard {
	return model.Permanent(face("Humility", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
				Mods:    []model.Mod{model.LoseAll{}, model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	}))
}
