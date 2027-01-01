package cards

import "mtg-engine/model"

// What several cards say of Angels.

const subtypeAngel = "Angel" // a creature type (205.3m)

// angel is "Angel": a permanent or a card with the creature type.
func angel() model.ObjectFilter {
	return model.ObjectFilter{Subtypes: model.ListOf(subtypeAngel)}
}

// angelToken is a "[size]/[size] white Angel creature token with flying".
func angelToken(size int) model.Token {
	return model.CreatureToken(size, size, model.NewColors(model.ColorWhite), subtypeAngel).With(model.KeywordFlying)
}
