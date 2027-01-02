package cards

import "mtg-engine/model"

// painManaAbilities are "{T}: Add {C}." and "{T}: Add [first] or [second]. This deals 1 damage to you.", of pain lands and talismans;
// "or" is an ability for each color, as for the two basic land types of a dual land (305.6).
func painManaAbilities(first, second model.Color) []model.Ability {
	deals := func(c model.Color) model.Ability {
		return model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: one(c), Damage: 1}
	}
	return []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 1}), deals(first), deals(second)}
}

// painManaSource is a permanent that has [painManaAbilities] and nothing else.
func painManaSource(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{Abilities: painManaAbilities(first, second)}))
}

func llanowarWastes() *model.OracleCard { return painManaSource("Llanowar Wastes", black, green) }

func yavimayaCoast() *model.OracleCard { return painManaSource("Yavimaya Coast", green, blue) }
