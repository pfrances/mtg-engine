package cards

import "mtg-engine/model"

// turbulentLand is a land with two basic land types, so their intrinsic abilities (305.6), that enters tapped unless your opponents control eight or more lands.
func turbulentLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "This land enters tapped unless your opponents control eight or more lands.",
				This: true,
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && !m.Tapped && !opponentsControlAtLeast(v, m.Controller, 8, land())
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Tapped = true
					return m
				},
			}}}}},
		},
	}))
}

// opponentsControlAtLeast reports whether the opponents of the player control n or more permanents that match, all of them counted together.
// The player is the one the land would enter under the control of, who isn't always the one the view is for.
func opponentsControlAtLeast(v model.View, p model.PlayerID, n int, f model.ObjectFilter) bool {
	theirs := 0
	for _, id := range v.Permanents(f) {
		if v.Object(id).Controller != p {
			theirs++
		}
	}
	return theirs >= n
}

func turbulentCrater() *model.OracleCard { return turbulentLand("Turbulent Crater", black, red) }

func turbulentShore() *model.OracleCard { return turbulentLand("Turbulent Shore", white, blue) }

func turbulentWetlands() *model.OracleCard { return turbulentLand("Turbulent Wetlands", blue, black) }

func turbulentFen() *model.OracleCard { return turbulentLand("Turbulent Fen", black, green) }

func turbulentMoor() *model.OracleCard { return turbulentLand("Turbulent Moor", white, black) }

func turbulentSprings() *model.OracleCard { return turbulentLand("Turbulent Springs", blue, red) }

func turbulentSteppe() *model.OracleCard { return turbulentLand("Turbulent Steppe", red, white) }

func turbulentWilderness() *model.OracleCard {
	return turbulentLand("Turbulent Wilderness", green, blue)
}
