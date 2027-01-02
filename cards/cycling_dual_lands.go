package cards

import "mtg-engine/model"

// cyclingDualLand is a land with two basic land types, so their intrinsic abilities (305.6), that enters tapped and has cycling {2}.
func cyclingDualLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.EntersTapped(),
			model.Cycling(model.Cost{Mana: cost(2)}),
		},
	}))
}

func glitteringMassif() *model.OracleCard { return cyclingDualLand("Glittering Massif", red, white) }

func umbralExpanse() *model.OracleCard { return cyclingDualLand("Umbral Expanse", white, black) }

func rainSlickedCopse() *model.OracleCard {
	return cyclingDualLand("Rain-Slicked Copse", green, blue)
}

func scatteredGroves() *model.OracleCard { return cyclingDualLand("Scattered Groves", green, white) }

func coastalPeak() *model.OracleCard { return cyclingDualLand("Coastal Peak", blue, red) }

func fetidPools() *model.OracleCard { return cyclingDualLand("Fetid Pools", blue, black) }

func festeringThicket() *model.OracleCard { return cyclingDualLand("Festering Thicket", black, green) }

func shelteredThicket() *model.OracleCard { return cyclingDualLand("Sheltered Thicket", red, green) }
