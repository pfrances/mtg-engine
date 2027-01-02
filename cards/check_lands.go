package cards

import "mtg-engine/model"

// checkLand is a land that enters tapped unless you control a land of one of the two basic land types, and taps for either color.
func checkLand(name, entersTapped, typ, orType string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnless(entersTapped, model.ObjectFilter{Subtypes: model.ListOf(typ, orType)}),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
		},
	}))
}

func clifftopRetreat() *model.OracleCard {
	return checkLand("Clifftop Retreat", "This land enters tapped unless you control a Mountain or a Plains.", "Mountain", "Plains", red, white)
}

func isolatedChapel() *model.OracleCard {
	return checkLand("Isolated Chapel", "This land enters tapped unless you control a Plains or a Swamp.", "Plains", "Swamp", white, black)
}

func hinterlandHarbor() *model.OracleCard {
	return checkLand("Hinterland Harbor", "This land enters tapped unless you control a Forest or an Island.", "Forest", "Island", green, blue)
}

func sunpetalGrove() *model.OracleCard {
	return checkLand("Sunpetal Grove", "This land enters tapped unless you control a Forest or a Plains.", "Forest", "Plains", green, white)
}

func dragonskullSummit() *model.OracleCard {
	return checkLand("Dragonskull Summit", "This land enters tapped unless you control a Swamp or a Mountain.", "Swamp", "Mountain", black, red)
}

func drownedCatacomb() *model.OracleCard {
	return checkLand("Drowned Catacomb", "This land enters tapped unless you control an Island or a Swamp.", "Island", "Swamp", blue, black)
}

func sulfurFalls() *model.OracleCard {
	return checkLand("Sulfur Falls", "This land enters tapped unless you control an Island or a Mountain.", "Island", "Mountain", blue, red)
}

func rootboundCrag() *model.OracleCard {
	return checkLand("Rootbound Crag", "This land enters tapped unless you control a Mountain or a Forest.", "Mountain", "Forest", red, green)
}

func woodlandCemetery() *model.OracleCard {
	return checkLand("Woodland Cemetery", "This land enters tapped unless you control a Swamp or a Forest.", "Swamp", "Forest", black, green)
}
