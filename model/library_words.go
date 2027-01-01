package model

// LibraryPosition is where in a library a card is put (401.4, 401.7): the number of cards above it, or [LibraryPositionBottom]. The zero value is [LibraryPositionTop].
type LibraryPosition int

const (
	LibraryPositionTop    LibraryPosition = 0
	LibraryPositionBottom LibraryPosition = -1
)

// NthFromTop is the position "Nth from the top" (401.7), n being at least 1: the first from the top is the top.
func NthFromTop(n int) LibraryPosition { return LibraryPosition(n - 1) }

// LibraryPlacement is how cards are put into their owners' libraries ([Ctx.PutIntoLibrary]).
type LibraryPlacement struct {
	At LibraryPosition
	// RandomOrder has the cards put in a random order, as the text says, rather than in the one their owner chooses (401.4).
	RandomOrder bool
}
