package engine

import (
	"slices"

	"mtg-engine/model"
)

// Library is the library of a player of a [Start], built by [NewLibrary]. The zero value is an empty library.
type Library struct {
	cards []string // NewLibrary's, from the bottom up
}

// NewLibrary returns the library of the cards with the names, from the bottom up, the last one on top, which its player draws next (121.1), as [Game.Library] lists them.
// It copies them.
func NewLibrary(cards ...string) Library {
	return Library{cards: slices.Clone(cards)}
}

// putLibrary puts player p's library in place.
func putLibrary(g *Game, p model.PlayerID, l Library) error {
	return putCards(g, p, model.ZoneLibrary, "library", l.cards)
}
