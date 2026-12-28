package cards

import "mtg-engine/model"

func templeOfTheFalseGod() *model.OracleCard {
	fiveLands := func(v model.View) bool { return len(v.Permanents(youControl(land()))) >= 5 }
	return model.Permanent(face("Temple of the False God", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 2}, Condition: fiveLands},
		},
	}))
}
