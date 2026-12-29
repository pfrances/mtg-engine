package cards

import "mtg-engine/model"

func regalImperiosaur() *model.OracleCard {
	return creatureCard(face("Regal Imperiosaur", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Dinosaur")}))},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	}))
}
