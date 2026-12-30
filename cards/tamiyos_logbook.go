package cards

import "mtg-engine/model"

func tamiyosLogbook() *model.OracleCard {
	return model.Permanent(face("Tamiyo's Logbook", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(5, blue), Tap: true},
				CostChange: func(v model.View) model.CostChange {
					return model.CostChange{Generic: -len(v.Permanents(youControl(another(artifact()))))}
				},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
