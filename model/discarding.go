package model

// Discarding is which cards an instruction has a player discard (701.9b). Its zero value is none.
type Discarding struct {
	// N is the number of cards, which the player discarding them chooses, unless AtRandom. A player who holds fewer discards them all (609.3).
	N int
	// AtRandom has the N cards picked at random (701.9b).
	AtRandom bool
	// Hand is "discards their hand": every card in it, whatever N says.
	Hand bool
}
