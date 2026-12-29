package cards

import "mtg-engine/model"

// What several cards say of Angels.

const subtypeAngel = "Angel" // a creature type (205.3m)

// angel is "Angel": a permanent or a card with the creature type.
func angel() model.ObjectFilter {
	return model.ObjectFilter{Subtypes: model.ListOf(subtypeAngel)}
}

// angelToken is a "[size]/[size] white Angel creature token with flying".
func angelToken(size int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Angel Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeAngel), Power: size, Toughness: size,
		ColorIndicator: model.NewColors(model.ColorWhite), Keywords: keywords(model.KeywordFlying),
	})
}
