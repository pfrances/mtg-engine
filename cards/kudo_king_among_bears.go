package cards

import "mtg-engine/model"

// Other creatures have base power and toughness 2/2 and are Bears in addition to their other types.
func kudoKingAmongBears() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Kudo, King Among Bears", ManaCost: cost(0, green, white), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf("Bear"),
		Power: 2, Toughness: 2,
		Oracle: "Other creatures have base power and toughness 2/2 and are Bears in addition to their other types.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: another(creature())},
				Mods:    []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}, model.AddSubtypes{Subtypes: model.ListOf("Bear")}},
			}},
		},
	})
}
