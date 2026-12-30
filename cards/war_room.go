package cards

import "mtg-engine/model"

func warRoom() *model.OracleCard {
	return model.Permanent(face("War Room", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(3), Tap: true, LifePerCommanderColor: true},
				Effect: model.Do(drawACard),
			},
		},
	}))
}
