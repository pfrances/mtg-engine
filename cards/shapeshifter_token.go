package cards

import "mtg-engine/model"

// shapeshifterToken is a colorless Shapeshifter creature token with changeling, of the given power and toughness.
func shapeshifterToken(power, toughness int) model.Token {
	return model.CreatureToken(power, toughness, 0, "Shapeshifter").WithAbilities("", changeling())
}
