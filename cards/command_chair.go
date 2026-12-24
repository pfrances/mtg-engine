package cards

import "mtg-engine/model"

func commandChair() *model.OracleCard {
	return model.Permanent(face("Command Chair", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: func(model.View) int { return 3 }},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Amount: greatestCommanderManaValue},
		},
	}))
}

// greatestCommanderManaValue returns "the greatest mana value among commanders you control" (202.3, 903.3d), 0 if you control none.
func greatestCommanderManaValue(v model.View) int {
	greatest := 0
	for _, id := range v.Permanents(youControl(model.ObjectFilter{})) {
		if o := v.Object(id); o.Commander {
			greatest = max(greatest, o.ManaValue())
		}
	}
	return greatest
}
