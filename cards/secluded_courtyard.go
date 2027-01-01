package cards

import "mtg-engine/model"

func secludedCourtyard() *model.OracleCard {
	return model.Permanent(face("Secluded Courtyard", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseTypeOfLand),
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{Only: creatureSpellsAndSourcesOfChosenType}},
		},
	}))
}

// creatureSpellsAndSourcesOfChosenType is "Spend this mana only to cast a creature spell of the chosen type or activate an ability of a creature source of the chosen type.".
func creatureSpellsAndSourcesOfChosenType(v model.View, use model.ManaUse) bool {
	if use.Source != 0 {
		return ofChosenType(creature()).Matches(v, v.Object(use.Source))
	}
	return creatureSpellsOfChosenType(v, use)
}
