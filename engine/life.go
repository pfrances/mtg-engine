package engine

// gainLife has the player gain n life (119.3); every gain of life goes through it.
func (g *Game) gainLife(p PlayerID, n int) {
	g.players[p].life += n
	g.changed()
}

// loseLife has the player lose n life (119.3); every loss of life goes through it.
func (g *Game) loseLife(p PlayerID, n int) {
	g.players[p].life -= n
	g.changed()
}
