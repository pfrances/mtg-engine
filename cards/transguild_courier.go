package cards

import "mtg-engine/model"

func transguildCourier() *model.OracleCard {
	return creatureCard(face("Transguild Courier", model.CopiableValues{
		Abilities: []model.Ability{
			// "Transguild Courier is all colors.", a characteristic-defining ability (604.3a).
			model.Static{
				Effect: model.Continuous{
					Objects: model.Matching{Filter: this()},
					Mods:    []model.Mod{model.SetColors{Colors: model.NewColors(white, blue, black, red, green)}},
				},
				CharacteristicDefining: true,
			},
		},
	}))
}
