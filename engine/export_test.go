package engine

// Scenario setup for the black-box tests: these put a game in a given state without playing up to it.

// PutOnTopOfLibrary puts the cards on the player's library one at a time, so the last one given ends up on top.
func PutOnTopOfLibrary(g *Game, p int, cards ...string) {
	g.players[p].library = append(g.players[p].library, cards...)
}

// PutInHand puts the cards into the player's hand.
func PutInHand(g *Game, p int, cards ...string) {
	g.players[p].hand = append(g.players[p].hand, cards...)
}
