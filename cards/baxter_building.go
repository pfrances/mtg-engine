package cards

import "mtg-engine/model"

func baxterBuilding() *model.OracleCard {
	toughness := withToughnessAtLeast(creature(), 4)
	return model.Permanent(face("Baxter Building", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Mana: cost(4), Tap: true}, Kind: model.ManaAbilityKindAnyCombination, Amount: func(model.View) int { return 4 }},
			model.ActivatedAbility{
				Cost:      model.Cost{Mana: cost(4), Tap: true},
				Condition: youControlA(toughness),
				Effect:    model.Do(drawACard),
			},
		},
	}))
}
