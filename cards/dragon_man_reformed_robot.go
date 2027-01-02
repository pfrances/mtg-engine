package cards

import (
	"slices"

	"mtg-engine/model"
)

func dragonManReformedRobot() *model.OracleCard {
	return model.Permanent(face("Dragon Man, Reformed Robot", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.PowerEqualTo(greatestNoncreatureManaValue),
		},
		Own: model.CastRules{Permissions: []model.CastPermission{{
			From: model.ZoneGraveyard, Spells: model.AnySpell,
			Additional: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
		}}},
	}))
}

// greatestNoncreatureManaValue returns "the greatest mana value among noncreature permanents you control and noncreature cards in your graveyard" (202.3), 0 if there are none.
func greatestNoncreatureManaValue(v model.View) int {
	greatest := 0
	for _, id := range slices.Concat(v.Permanents(youControl(noncreature())), v.Graveyard(v.You(), noncreature())) {
		greatest = max(greatest, v.Object(id).ManaValue())
	}
	return greatest
}
