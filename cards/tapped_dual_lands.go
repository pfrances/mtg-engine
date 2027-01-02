package cards

import "mtg-engine/model"

// tappedDualLand is a land with two basic land types, so their intrinsic abilities (305.6), that enters tapped.
func tappedDualLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.EntersTapped(),
		},
	}))
}

func hauntedMire() *model.OracleCard { return tappedDualLand("Haunted Mire", black, green) }

func moltenTributary() *model.OracleCard { return tappedDualLand("Molten Tributary", blue, red) }

func sacredPeaks() *model.OracleCard { return tappedDualLand("Sacred Peaks", red, white) }

func sunlitMarsh() *model.OracleCard { return tappedDualLand("Sunlit Marsh", white, black) }

func tangledIslet() *model.OracleCard { return tappedDualLand("Tangled Islet", green, blue) }
