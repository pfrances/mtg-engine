package engine

import (
	"slices"

	"mtg-engine/engine/internal/libraries"
	"mtg-engine/model"
)

// Library is the library of a player of a [Start], built by [NewLibrary]. The zero value is an empty library.
type Library struct {
	cards    []string // NewLibrary's, from the bottom up
	shuffled bool     // their order is unknown
	top      []string // the cards stated on top of those, from the bottom up
}

// NewLibrary returns the library of the cards with the names, from the bottom up, the last one on top, which its player draws next (121.1), as [Game.Library] lists them.
// It copies them.
func NewLibrary(cards ...string) Library {
	return Library{cards: slices.Clone(cards)}
}

// Shuffled returns the library with the order of [NewLibrary]'s cards unknown (701.24a).
// Nothing is shuffled here: the game orders them as it starts, with [Config.Seed], so one configuration is one game.
// A start holds no history, so nobody shuffled: no ability triggers.
func (l Library) Shuffled() Library {
	l.shuffled = true
	return l
}

// WithTop returns the library with the cards with the names on top of it, in the order listed, from the bottom up: the last one is drawn next (121.1),
// so WithTop("Forest", "Sol Ring") has Sol Ring drawn, then Forest. A second call puts its cards above the first one's.
// Their order stays as stated, whether or not the rest is [Library.Shuffled]. No player knows them, but a top card an effect in play shows (401.5):
// a start doesn't say who looked (401.2).
func (l Library) WithTop(cards ...string) Library {
	l.top = slices.Concat(l.top, cards)
	return l
}

// putLibrary puts player p's library in place: [NewLibrary]'s cards in turn, then, if their order is unknown, a shuffle of them as of a deck's (103.3),
// then the cards stated on top. The objects' IDs keep the order of the two lists, one after the other.
func putLibrary(g *Game, p model.PlayerID, l Library) error {
	if err := putCards(g, p, model.ZoneLibrary, "library", l.cards); err != nil {
		return err
	}
	if l.shuffled {
		libraries.Shuffle(&g.world, (*asks)(g), p)
	}
	return putCards(g, p, model.ZoneLibrary, "library", l.top)
}
