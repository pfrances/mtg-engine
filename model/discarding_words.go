package model

// DiscardCause is what has a player discard a card (701.9a); its zero value, for a move that is no discard.
type DiscardCause uint8

const (
	DiscardCauseEffect   DiscardCause = iota + 1 // an instruction of a spell or ability
	DiscardCauseCost                             // paying a cost (118, 602.2b)
	DiscardCauseHandSize                         // down to their maximum hand size, in the cleanup step (514.1)
)
