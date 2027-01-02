package engine

// A fault is something done wrong as a game is played, which the game passes over to go on: what it comes to from then on is not to be trusted.

// Fault returns the first fault of the game, nil if it has had none, whether it checks anything or not ([Checks]). A clone has its game's, and keeps its own from then on.
//
// A choice of the game's [Chooser] that isn't legal is one, wrapping [ErrIllegalChoice] with what it chose and the choice: [DefaultChooser]'s is played in its place.
// [Game.Choose] returns its error to the caller instead.
// So is a token or an emblem an effect was to create that can't be ([model.Token.Check], [model.Emblem.Check]), and a token of a card's name whose card can't
// be ([model.OracleCard.Check]) or is an instant or sorcery card (111.5): it isn't created.
func (g *Game) Fault() error { return g.driver.fault }

// keepFault keeps the fault, unless the game has one already.
func (d *driver) keepFault(err error) {
	if d.fault == nil {
		d.fault = err
	}
}
