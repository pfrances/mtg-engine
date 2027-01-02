package cards

import "mtg-engine/model"

// bondLand is a land that enters tapped unless you have two or more opponents, and taps for either of two colors.
func bondLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnlessOpponents("This land enters tapped unless you have two or more opponents.", 2),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
		},
	}))
}

func seaOfClouds() *model.OracleCard { return bondLand("Sea of Clouds", white, blue) }

func vaultOfChampions() *model.OracleCard { return bondLand("Vault of Champions", white, black) }

func trainingCenter() *model.OracleCard { return bondLand("Training Center", blue, red) }

func morphicPool() *model.OracleCard { return bondLand("Morphic Pool", blue, black) }

func bountifulPromenade() *model.OracleCard { return bondLand("Bountiful Promenade", green, white) }

func luxurySuite() *model.OracleCard { return bondLand("Luxury Suite", black, red) }

func rejuvenatingSprings() *model.OracleCard { return bondLand("Rejuvenating Springs", green, blue) }

func spectatorSeating() *model.OracleCard { return bondLand("Spectator Seating", red, white) }

func spireGarden() *model.OracleCard { return bondLand("Spire Garden", red, green) }

func undergrowthStadium() *model.OracleCard { return bondLand("Undergrowth Stadium", black, green) }
