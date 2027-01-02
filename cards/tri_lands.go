package cards

import "mtg-engine/model"

// triLand is a land that enters tapped and taps for any of three colors.
func triLand(name string, first, second, third model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.AddsMana(one(third)),
		},
	}))
}

func seasideCitadel() *model.OracleCard { return triLand("Seaside Citadel", green, white, blue) }

func nomadOutpost() *model.OracleCard { return triLand("Nomad Outpost", red, white, black) }

func arcaneSanctum() *model.OracleCard { return triLand("Arcane Sanctum", white, blue, black) }

func mysticMonastery() *model.OracleCard { return triLand("Mystic Monastery", blue, red, white) }

func crumblingNecropolis() *model.OracleCard {
	return triLand("Crumbling Necropolis", blue, black, red)
}

func savageLands() *model.OracleCard { return triLand("Savage Lands", black, red, green) }

func frontierBivouac() *model.OracleCard { return triLand("Frontier Bivouac", green, blue, red) }

func jungleShrine() *model.OracleCard { return triLand("Jungle Shrine", red, green, white) }

func opulentPalace() *model.OracleCard { return triLand("Opulent Palace", black, green, blue) }

func sandsteppeCitadel() *model.OracleCard { return triLand("Sandsteppe Citadel", white, black, green) }
