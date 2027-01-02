package cards

import "mtg-engine/model"

// battleLand is a land with two basic land types, so their intrinsic abilities (305.6), that enters tapped unless you control two or more basic lands.
func battleLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.EntersTappedUnlessYouControl("This land enters tapped unless you control two or more basic lands.", 2, basicLand()),
		},
	}))
}

func radiantSummit() *model.OracleCard { return battleLand("Radiant Summit", red, white) }

func eclipsedSteppe() *model.OracleCard { return battleLand("Eclipsed Steppe", white, black) }

func canopyVista() *model.OracleCard { return battleLand("Canopy Vista", green, white) }

func soddenVerdure() *model.OracleCard { return battleLand("Sodden Verdure", green, blue) }

func smolderingMarsh() *model.OracleCard { return battleLand("Smoldering Marsh", black, red) }

func sunkenHollow() *model.OracleCard { return battleLand("Sunken Hollow", blue, black) }

func scorchedGeyser() *model.OracleCard { return battleLand("Scorched Geyser", blue, red) }

func cinderGlade() *model.OracleCard { return battleLand("Cinder Glade", red, green) }

func vernalFen() *model.OracleCard { return battleLand("Vernal Fen", black, green) }
