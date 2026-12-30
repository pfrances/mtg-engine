package model

// Discarding is which cards an instruction has a player discard (701.9b). Its zero value is none.
type Discarding struct {
	// N is the number of cards, which the player discarding them chooses, unless AtRandom or YouChoose. A player who holds no more discards them all (609.3).
	N int
	// Filter is which cards of the hand may be discarded: "a nonland card". The zero value is any card, and every other field speaks of those it allows.
	Filter ObjectFilter
	// YouChoose has you, the controller of the spell or ability, choose the N cards of the hand of each player discarding, unless AtRandom or Hand: "Target player reveals their hand. You choose a card from it" (701.9b). The player reveals the hand, all of it.
	YouChoose bool
	// AtRandom has the N cards picked at random (701.9b).
	AtRandom bool
	// Hand is "discards their hand": every card of it that Filter allows, whatever N says.
	Hand bool
}

// DiscardCause is what has a player discard a card (701.9a); its zero value, for a move that is no discard.
type DiscardCause uint8

const (
	DiscardCauseEffect   DiscardCause = iota + 1 // an instruction of a spell or ability
	DiscardCauseCost                             // paying a cost (118, 602.2b)
	DiscardCauseHandSize                         // down to their maximum hand size, in the cleanup step (514.1)
)
