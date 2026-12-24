package cards

import "mtg-engine/model"

func spireOfIndustry() *model.OracleCard {
	return model.Permanent(face("Spire of Industry", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{
				Cost:      model.Cost{Tap: true, Life: 1},
				Kind:      model.ManaAbilityKindAnyColor,
				Condition: youControlA(artifact()),
			},
		},
	}))
}
